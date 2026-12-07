#!/usr/bin/env python3

import argparse
import os
import platform
import re
import subprocess
import tempfile
from datetime import datetime, timezone
from pathlib import Path


def cpu_model():
    try:
        for line in Path("/proc/cpuinfo").read_text().splitlines():
            if line.startswith("model name"):
                return line.split(":", 1)[1].strip()
    except OSError:
        pass
    return platform.processor() or platform.machine()


def git_commit_info(repo="."):
    """Resolve the full commit SHA, date, subject and branch inside repo."""
    sha, date, subject = subprocess.check_output(
        ["git", "log", "-1", "--format=%H%n%cI%n%s"], text=True, cwd=repo
    ).splitlines()
    branch = subprocess.check_output(
        ["git", "branch", "--show-current"], text=True, cwd=repo
    ).strip()
    return {"sha": sha, "date": date, "subject": subject, "branch": branch}


def collect_header(cmd, dirty, repo=".", commit=None):
    go_version = subprocess.check_output(["go", "version"], text=True, cwd=repo).strip()
    goos, goarch, gomaxprocs, gogc, cgo_enabled = subprocess.check_output(
        ["go", "env", "GOOS", "GOARCH", "GOMAXPROCS", "GOGC", "CGO_ENABLED"],
        text=True,
        cwd=repo,
    ).splitlines()
    header = [
        f"# date: {datetime.now(timezone.utc).isoformat()}",
        f"# go version: {go_version}",
        f"# GOOS/GOARCH: {goos}/{goarch}",
        f"# CPU: {cpu_model()}",
        f"# NumCPU: {os.cpu_count()}",
        f"# GOMAXPROCS: {gomaxprocs}",
        f"# GOGC: {gogc}",
        f"# CGO_ENABLED: {cgo_enabled}",
        f"# worktree: {'dirty' if dirty else 'clean'}",
        f"# cmd: {' '.join(cmd)}",
    ]
    if commit:
        header.extend(
            [
                f"# commit: {commit['sha']}",
                f"# commit-date: {commit['date']}",
                f"# commit-subject: {commit['subject']}",
                f"# branch: {commit['branch'] or '(detached)'}",
            ]
        )
    header.append("")
    return header


def warm_go_mod_cache(cwd=None):
    # Download modules upfront so `go: downloading ...` progress does not appear in the benchmarks.
    subprocess.check_call(["go", "mod", "download"], cwd=cwd)


def run_and_tee(cmd, output_path, cwd=None, header_lines=()):
    with output_path.open("w") as output:
        for line in header_lines:
            output.write(line + "\n")
        process = subprocess.Popen(
            cmd,
            stdout=subprocess.PIPE,
            text=True,
            bufsize=1,
            cwd=cwd,
        )
        assert process.stdout is not None
        for line in process.stdout:
            print(line, end="")
            output.write(line)
        returncode = process.wait()
        if returncode != 0:
            output_path.unlink(missing_ok=True)
            raise subprocess.CalledProcessError(returncode, cmd)


def main():
    parser = argparse.ArgumentParser(
        description="Run and compare benchmarks for a Go package."
    )
    parser.add_argument("folder", help="package folder to benchmark, for example lex")
    parser.add_argument("--commit", help="commit hash (long or short) to benchmark on")
    parser.add_argument("--benchtime", default="1s", help="benchtime passed to go test")
    parser.add_argument("--count", type=int, default=10, help="count passed to go test")
    args = parser.parse_args()

    folder = Path(args.folder)
    if folder.is_file():
        benchmark_dir = Path("benchmarks") / folder.parent.name / folder.stem
    elif folder.is_dir():
        benchmark_dir = Path("benchmarks") / folder.name
    else:
        parser.error(f"folder does not exist: {args.folder}")

    benchmark_dir.mkdir(parents=True, exist_ok=True)

    existing = []
    for path in benchmark_dir.glob("*.bench"):
        match = re.fullmatch(r"(\d+)-.+\.bench", path.name)
        if match:
            existing.append((int(match.group(1)), path))

    previous = max(existing, default=None, key=lambda item: item[0])
    number = previous[0] + 1 if previous else 1

    if folder.is_file():
        # A single test file cannot be passed to `go test` on its own, because it would be compiled
        # without the rest of its package, hence building a pattern of benchmarks to run.
        package = f"./{folder.parent.as_posix()}"
        names = re.findall(r"^func (Benchmark\w+)\(", folder.read_text(), re.MULTILINE)
        bench = "^(" + "|".join(names) + ")$" if names else "."
    else:
        package = f"./{folder.as_posix()}"
        bench = "."
    cmd = ["go", "test", f"-bench={bench}", "-benchmem", f"-benchtime={args.benchtime}", f"-count={args.count}", "-run=NONE", package]

    if args.commit:
        worktree = tempfile.mkdtemp(prefix="bench-")
        subprocess.check_call(["git", "worktree", "add", worktree, args.commit])
        try:
            # Resolve the commit inside the worktree we actually bench in.
            commit = git_commit_info(worktree)
            benchmark = benchmark_dir / f"{number:02d}-{commit['sha'][:12]}.bench"
            header = collect_header(cmd, dirty=False, repo=worktree, commit=commit)
            warm_go_mod_cache(cwd=worktree + "/go")
            run_and_tee(cmd, benchmark, cwd=worktree + "/go", header_lines=header)
        finally:
            subprocess.check_call(["git", "worktree", "remove", "--force", worktree])
    else:
        status = subprocess.check_output(["git", "status", "--porcelain"], text=True)
        dirty = bool(status.strip())
        commit = git_commit_info()
        benchmark = benchmark_dir / f"{number:02d}-{commit['sha'][:12]}.bench"
        header = collect_header(cmd, dirty, commit=commit)
        warm_go_mod_cache(cwd="go" if Path("go").is_dir() else None)
        run_and_tee(cmd, benchmark, header_lines=header)

    print(f"Saved benchmark to {benchmark}")

    if previous:
        comparison = benchmark_dir / f"{previous[0]:02d}vs{number:02d}.benchstat"
        run_and_tee(["benchstat", str(previous[1]), str(benchmark)], comparison)
        print(f"Saved comparison to {comparison}")


if __name__ == "__main__":
    main()
