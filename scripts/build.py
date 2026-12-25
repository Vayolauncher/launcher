"""Build the portable Windows x64 launcher and NSIS installers from a clean checkout."""
import argparse
import hashlib
import os
from pathlib import Path
import shutil
import subprocess
import zipfile

root = Path(__file__).resolve().parents[1]
src = root / 'src'
setup = root / 'installer'
app = root / 'Vayolaunch'
runtime = app / 'runtime'
windows = dict(os.environ, GOOS='windows', GOARCH='amd64', CGO_ENABLED='0')


def run(*args, cwd=root, env=None):
    subprocess.run(args, cwd=cwd, env=env, check=True)


def build(directory, dest, flags):
    run('go', 'test', '-buildvcs=false', './...', cwd=directory)
    run('go', 'build', '-buildvcs=false', '-trimpath', '-ldflags='+flags,
        '-o', str(dest), '.', cwd=directory, env=windows)


def checksum(path):
    digest = hashlib.sha256()
    with path.open('rb') as f:
        for chunk in iter(lambda: f.read(1024 * 1024), b''):
            digest.update(chunk)
    return digest.hexdigest()


def nsis(web):
    flag = '/DWEB' if os.name == 'nt' else '-DWEB'
    run('makensis', *([flag] if web else []), 'setup.nsi', cwd=setup)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--no-installer', action='store_true')
    parser.add_argument('--full', action='store_true')
    args = parser.parse_args()
    if app.exists():
        raise SystemExit('Build in a fresh checkout. The Vayolaunch directory already exists.')
    app.mkdir()
    build(src, app / 'Vayolaunch.exe', '-s -w -H=windowsgui')
    build(setup, setup / 'temurin.exe', '-s -w')
    shutil.copytree(root / 'third_party', app / 'sources')
    shutil.copytree(src, app / 'sources' / 'Vayolaunch', ignore=shutil.ignore_patterns(
        '*.exe', '*.log', 'VayolaunchData', 'client-id.txt', '.env*', 'node_modules'))
    (app / 'START-RU.txt').write_bytes((src / 'README.md').read_text(encoding='utf-8')
                                      .replace('\n', '\r\n').encode('utf-8-sig'))
    if args.full:
        run('go', 'run', '-buildvcs=false', '.', str(runtime), cwd=setup)
    files = sorted(f for f in app.rglob('*') if f.is_file())
    manifest = ''.join(f'{checksum(f)}  {f.relative_to(app).as_posix()}\r\n' for f in files)
    (app / 'SHA256.txt').write_bytes(manifest.encode())
    if not args.no_installer:
        nsis(True)
    if args.full:
        with zipfile.ZipFile(root / 'Vayolaunch-0.4.0-win64.zip', 'w') as archive:
            for f in files + [app / 'SHA256.txt']:
                method = zipfile.ZIP_STORED if f.suffix in ('.zip', '.jar', '.png') else zipfile.ZIP_DEFLATED
                archive.write(f, f.relative_to(root), compress_type=method)
        if not args.no_installer:
            nsis(False)


if __name__ == '__main__':
    main()
