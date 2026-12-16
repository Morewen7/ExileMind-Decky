import asyncio, json, os, time, subprocess, shutil
from pathlib import Path
import decky


def text(v, limit):
    if not isinstance(v, str) or not v.strip() or len(v) > limit or not v.isprintable():
        raise ValueError("Invalid text")
    return v.strip()


def validate(d):
    if not isinstance(d, dict) or d.get("format") != "exile-mind/1":
        raise ValueError("Invalid format")
    steps = d.get("steps")
    if not isinstance(steps, list) or not 1 <= len(steps) <= 40:
        raise ValueError("Invalid steps")
    return dict(
        format="exile-mind/1",
        title=text(d.get("title"), 80),
        author=text(d.get("author"), 32),
        goal=text(d.get("goal"), 180),
        category=text(d.get("category"), 24),
        steps=[text(v, 90) for v in steps],
    )


class Plugin:
    proc = None

    async def _main(self):
        self.lock = asyncio.Lock()
        self.base = Path(decky.DECKY_PLUGIN_SETTINGS_DIR)
        self.base.mkdir(exist_ok=True, parents=True)
        self.file = self.base / "session.json"
        self.s = dict(lang="ru", Start=0, Elapsed=0, Maps=0, Boss=0)
        if self.file.exists():
            self.s.update(json.loads(self.file.read_text()))
        self.error = ""
        self.diag = "HUD выключен"
        self.display = ":0"

    def _local(self, message):
        if self.s["lang"] == "en":
            for ru, en in (
                ("HUD выключен", "HUD off"),
                ("код ", "exit code "),
                ("нет ответа", "no response"),
                ("В ZIP не найден bin/hud", "Missing bin/hud in ZIP"),
                ("Дисплей ", "Display "),
                (
                    " не подтвердил открытие окна за 3 с",
                    " did not confirm a window within 3 s",
                ),
                ("нет меток Gamescope", "no Gamescope markers"),
                ("окно открыто", "window mapped"),
                ("других HUD", "other HUDs"),
                ("окно не показано", "window not mapped"),
            ):
                message = message.replace(ru, en)
        return message

    def _alive(self):
        return self.proc is not None and self.proc.poll() is None

    def _save(self):
        tmp = self.file.with_suffix(".tmp")
        tmp.write_text(json.dumps(self.s))
        tmp.replace(self.file)

    def _send(self):
        self.proc.stdin.write((json.dumps(self.s) + "\n").encode())
        self.proc.stdin.flush()

    async def _stop(self):
        if self._alive():
            self.proc.terminate()
            for _ in range(15):
                if not self._alive():
                    break
                await asyncio.sleep(0.04)
            if self._alive():
                self.proc.kill()
                self.proc.wait()
        self.proc = None

    def _exit_info(self):
        code = self.proc.poll()
        raw = (
            (self.proc.stderr.read(8192) or b"")
            .decode(errors="replace")
            .strip()
            .splitlines()
        )
        return (
            "HUD "
            + self.display
            + " · код "
            + str(code)
            + " · "
            + (raw[-1][-220:] if raw else "нет ответа")
        )

    async def _launch(self):
        binary = Path(decky.DECKY_PLUGIN_DIR) / "bin" / "hud"
        if not binary.is_file():
            raise OSError("В ZIP не найден bin/hud")
        if not os.access(binary, os.X_OK):
            run = Path(decky.DECKY_PLUGIN_RUNTIME_DIR)
            run.mkdir(exist_ok=True, parents=True)
            binary = Path(shutil.copyfile(binary, run / "exile-hud"))
            binary.chmod(0o700)
        env = os.environ.copy()
        env["DISPLAY"] = self.display
        self.proc = subprocess.Popen(
            [str(binary)],
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            env=env,
        )
        os.set_blocking(self.proc.stdout.fileno(), False)
        os.set_blocking(self.proc.stderr.fileno(), False)
        self._send()
        response = b""
        for _ in range(60):
            await asyncio.sleep(0.05)
            if not self._alive():
                self.error = self._exit_info()
                self.proc = None
                return
            response += self.proc.stdout.read(4096) or b""
            if b"\n" in response:
                self.diag = response.decode(errors="replace").strip()[:300]
                return
        self.error = "Дисплей " + self.display + " не подтвердил открытие окна за 3 с"
        await self._stop()

    async def _unload(self):
        await self._stop()

    async def control(self, action: str):
        async with self.lock:
            s = self.s
            now = int(time.time())
            if action == "language":
                s["lang"] = "en" if s["lang"] == "ru" else "ru"
                self.error = ""
            elif action == "import":
                try:
                    path = Path.home() / "Downloads" / "ExileMind.json"
                    with path.open("rb") as f:
                        raw = f.read(32769)
                    if len(raw) > 32768:
                        raise ValueError()
                    route = validate(json.loads(raw))
                except (OSError, ValueError, RecursionError):
                    return dict(
                        s,
                        visible=self._alive(),
                        error=(
                            "Check ~/Downloads/ExileMind.json and the route format"
                            if s["lang"] == "en"
                            else "Проверь ~/Downloads/ExileMind.json и формат стратегии"
                        ),
                        diag=self._local(self.diag),
                        display=self.display,
                    )
                if route != s.get("route"):
                    s.update(route=route, index=0)
                self.error = ""
            elif action == "drop":
                s.pop("route", None)
                s.pop("index", None)
            elif action in ("next", "prev") and s.get("route"):
                s["index"] = max(
                    0,
                    min(
                        len(s["route"]["steps"]),
                        s["index"] + (1 if action == "next" else -1),
                    ),
                )
            elif action == "timer":
                if s["Start"]:
                    s["Elapsed"] += max(0, now - s["Start"])
                    s["Start"] = 0
                else:
                    s["Start"] = now
            elif action in ("Maps+", "Boss+", "Maps-", "Boss-"):
                k = action[:-1]
                s[k] = max(0, s[k] + (1 if action[-1] == "+" else -1))
            elif action == "reset":
                s.update(Start=0, Elapsed=0, Maps=0, Boss=0)
            if action not in ("status", "hud"):
                self._save()
            try:
                if action in ("hud", "alternate"):
                    self.error = ""
                    was_running = self._alive()
                    await self._stop()
                    self.diag = "HUD выключен"
                    if action == "alternate":
                        self.display = ":1" if self.display == ":0" else ":0"
                    if not was_running or action == "alternate":
                        await self._launch()
                elif self._alive() and action != "status":
                    self._send()
                if self.proc and not self._alive():
                    self.error = self._exit_info()
                    self.proc = None
                    self.diag = "HUD выключен"
            except OSError as ex:
                self.error = str(ex)
                await self._stop()
                self.diag = "HUD выключен"
            return dict(
                s,
                visible=self._alive(),
                error=self._local(self.error),
                diag=self._local(self.diag),
                display=self.display,
            )
