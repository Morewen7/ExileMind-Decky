import sys, tempfile, types, asyncio, pathlib

sys.path.insert(0, ".")
with tempfile.TemporaryDirectory() as tmp:
    sys.modules["decky"] = types.SimpleNamespace(
        DECKY_PLUGIN_SETTINGS_DIR=tmp, DECKY_PLUGIN_DIR=tmp
    )
    import main

    async def test():
        p = main.Plugin()
        await p._main()
        f = pathlib.Path(tmp) / "bin/hud"
        f.parent.mkdir()
        f.write_text(
            '#!/bin/sh\nread data\nif [ "$DISPLAY" = ":0" ]; then echo "bad display" >&2; exit 1; fi\necho "X11 :1 ok"\nread data\n'
        )
        f.chmod(0o700)
        r = await p.control("hud")
        assert not r["visible"] and "bad display" in r["error"], r
        r = await p.control("alternate")
        assert r["visible"] and ":1" in r["diag"], r
        assert not (await p.control("hud"))["visible"]

    asyncio.run(test())
    print("ok")
