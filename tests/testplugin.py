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
        assert (await p.control("language"))["lang"] == "en"
        assert (await p.control("status"))["diag"] == "HUD off"
        assert (await p.control("Maps-"))["Maps"] == 0
        assert (await p.control("timer"))["Start"]
        await p.control("Maps+")
        await p.control("Boss+")
        assert not (await p.control("timer"))["Start"]
        q = main.Plugin()
        await q._main()
        assert q.s["lang"] == "en"
        assert (await q.control("language"))["lang"] == "ru"
        assert q.s["Boss"] == q.s["Maps"] == 1
        assert (await q.control("reset"))["Maps"] == 0
        await p._unload()

    asyncio.run(test())
