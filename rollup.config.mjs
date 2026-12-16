import resolve from "@rollup/plugin-node-resolve";
import fs from "node:fs";
export default {
  input: "ui.js",
  plugins: [
    {
      name: "version",
      transform(code, id) {
        if (id.endsWith("/ui.js"))
          return code.replace(
            "__VERSION__",
            JSON.parse(fs.readFileSync("package.json", "utf8")).version,
          );
      },
    },
    {
      name: "manifest",
      resolveId(id) {
        if (id === "@decky/manifest") return id;
      },
      load(id) {
        if (id === "@decky/manifest")
          return "export default " + fs.readFileSync("plugin.json", "utf8");
      },
    },
    resolve(),
  ],
  output: { file: "dist/index.js", format: "esm" },
};
