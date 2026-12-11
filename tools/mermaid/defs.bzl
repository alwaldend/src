"""Build actions for rendering Mermaid source diagrams."""

load(":theme.bzl", "MermaidThemeInfo")

def _theme_inputs(ctx):
    if MermaidThemeInfo in ctx.attr.theme:
        theme = ctx.attr.theme[MermaidThemeInfo]
        if not ctx.attr.native:
            fail("a bundled theme requires native rendering")
        for name, explicit, bundled in [
            ("palette", ctx.file.palette, theme.palette),
            ("label_font", ctx.file.label_font, theme.font),
            ("label_font_license", ctx.file.label_font_license, theme.font_license),
        ]:
            if explicit and explicit != bundled:
                fail("{} conflicts with the bundled theme".format(name))
        return theme

    files = ctx.attr.theme[DefaultInfo].files.to_list()
    if len(files) != 1 or not files[0].basename.endswith(".json"):
        fail("theme must provide MermaidThemeInfo or one JSON configuration file")
    return struct(
        config = files[0],
        palette = ctx.file.palette,
        font = ctx.file.label_font or ctx.file._label_font,
        font_license = ctx.file.label_font_license,
    )

def _mermaid_svg_impl(ctx):
    source = ctx.file.src
    theme = _theme_inputs(ctx)
    output = ctx.outputs.out

    if not output.basename.endswith(".svg"):
        fail("out must name an .svg file, got: {}".format(output.basename))

    outputs = [output]
    if ctx.attr.native and (ctx.attr.plain or not theme.palette or not ctx.outputs.dark_out):
        fail("native rendering requires a palette and dark_out, and cannot be plain")
    if not ctx.attr.native and (theme.palette or ctx.outputs.dark_out):
        fail("palette and dark_out require native rendering")
    plain = ctx.attr.plain
    if ctx.attr.native and not theme.font_license:
        fail("native rendering requires label_font_license for CLI font embedding")
    label_font = theme.font

    args = ctx.actions.args()
    args.add("--input", source.path)
    args.add("--output", output.path)
    args.add("--browser", ctx.executable._browser.path)
    args.add("--background", "white")

    if plain:
        # A plain render asks Mermaid for its own defaults, so the repository
        # theme and the pinned fonts are deliberately not inputs.
        args.add("--plain")
    else:
        args.add("--config", theme.config.path)
        if ctx.attr.native:
            args.add("--native")
            args.add("--font-subsetter", ctx.executable._font_subsetter.path)
            args.add("--font-license", theme.font_license.path)
            args.add("--palette", theme.palette.path)
            args.add("--dark-output", ctx.outputs.dark_out.path)
            outputs.append(ctx.outputs.dark_out)

        # The selected label face travels inside the rendered document, so a
        # consumer that can load no webfont still shows the glyphs the
        # renderer measured.
        args.add("--font", label_font.path)

        # The render exposes exactly these directories to Chrome through
        # Fontconfig, so no family resolves from the host. Every file in an
        # exposed directory becomes reachable, so each holds one repository-owned
        # family.
        font_files = ctx.files._body_fonts + ctx.files._label_fonts + [label_font]
        font_directories = {}
        for font in font_files:
            font_directories[font.dirname] = None
        for directory in font_directories:
            args.add("--font-directory", directory)

    inputs = [source]
    if not plain:
        inputs.append(theme.config)
        if theme.palette:
            inputs.append(theme.palette)
        inputs = inputs + ctx.files._body_fonts + ctx.files._label_fonts + [label_font]

    if ctx.attr.native:
        inputs.append(theme.font_license)

    ctx.actions.run(
        arguments = [args],
        env = {
            "BAZEL_BINDIR": ctx.bin_dir.path,
            # Declared File.path values are relative to the action execroot.
            "JS_BINARY__NO_CD_BINDIR": "1",
        },
        executable = ctx.executable._render,
        inputs = inputs,
        mnemonic = "MermaidSvg",
        outputs = outputs,
        progress_message = "Rendering Mermaid SVG %{label}",
        tools = [
            ctx.attr._browser[DefaultInfo].files_to_run,
            ctx.attr._render[DefaultInfo].files_to_run,
        ] + ([ctx.attr._font_subsetter[DefaultInfo].files_to_run] if ctx.attr.native else []),
    )

    return [DefaultInfo(files = depset(outputs))]

mermaid_svg = rule(
    implementation = _mermaid_svg_impl,
    doc = "Renders one Mermaid source file to a declared SVG output.",
    attrs = {
        "src": attr.label(
            allow_single_file = [".mmd"],
            mandatory = True,
            doc = "Mermaid source file.",
        ),
        "out": attr.output(
            mandatory = True,
            doc = "Rendered .svg output.",
        ),
        "plain": attr.bool(
            default = False,
            doc = "Render with Mermaid's own defaults: no repository theme, " +
                  "no paint-order post-processing, and no pinned fonts. The " +
                  "output is then neither themed nor hermetic, and is intended " +
                  "for comparing against the upstream appearance.",
        ),
        "theme": attr.label(
            allow_files = [".json"],
            default = "//tools/mermaid:theme.json",
            doc = "Bundled MermaidThemeInfo for native rendering, or one JSON " +
                  "configuration file. Diagram directives still override the configuration.",
        ),
        "native": attr.bool(
            default = False,
            doc = "Render light/dark variants using native Mermaid APIs without SVG post-processing.",
        ),
        "palette": attr.label(
            allow_single_file = [".json"],
            doc = "Light/dark theme-variable colors for a standalone JSON theme; requires native rendering.",
        ),
        "dark_out": attr.output(
            doc = "Dark SVG output for native rendering.",
        ),
        "label_font_license": attr.label(
            allow_single_file = True,
            doc = "License belonging to label_font; required for native rendering with a standalone JSON theme.",
        ),
        "label_font": attr.label(
            allow_single_file = [".ttf"],
            doc = "Optional embedded font for a standalone JSON theme; must match a bundled theme if provided.",
        ),
        "_label_font": attr.label(
            allow_single_file = [".ttf"],
            default = "//tools/mermaid/fonts:ArchitectsDaughter-Regular.ttf",
            doc = "Handwriting face embedded in the rendered document, so the " +
                  "output keeps its measured text metrics without a webfont.",
        ),
        "_body_fonts": attr.label(
            default = "@com_github_liberationfonts_liberation_fonts//:fonts",
            doc = "Pinned fonts the theme falls back to.",
        ),
        "_label_fonts": attr.label(
            default = "//tools/mermaid/fonts:fonts",
            doc = "Pinned handwriting font the theme labels diagrams with.",
        ),
        "_browser": attr.label(
            cfg = "exec",
            default = "@com_google_chrome_headless_shell//:chrome_headless_shell_binary",
            executable = True,
        ),
        "_render": attr.label(
            cfg = "exec",
            default = "//tools/mermaid/cmd/render",
            executable = True,
        ),
        "_font_subsetter": attr.label(
            cfg = "exec",
            default = "//tools/mermaid/cmd/subset_font",
            executable = True,
        ),
    },
)

def _mermaid_webp_impl(ctx):
    source = ctx.file.src
    rendered = source.extension == "svg"
    if rendered and ctx.attr.native:
        fail("a rendered SVG already contains its selected appearance")
    theme = _theme_inputs(ctx)
    output = ctx.outputs.out

    if not output.basename.endswith(".webp"):
        fail("out must name a .webp file, got: {}".format(output.basename))
    if ctx.attr.native and not theme.palette:
        fail("native rendering requires a palette")
    if not ctx.attr.native and theme.palette:
        fail("palette requires native rendering")
    if not ctx.attr.native and ctx.attr.color_scheme != "light":
        fail("a dark color_scheme requires native rendering")
    if ctx.attr.scale <= 0:
        fail("scale must be a positive integer")
    if ctx.attr.aspect_ratio and (len(ctx.attr.aspect_ratio) != 2 or min(ctx.attr.aspect_ratio) <= 0):
        fail("aspect_ratio must contain two positive integers")

    if ctx.attr.native and not theme.font_license:
        fail("native rendering requires label_font_license for CLI font embedding")
    label_font = theme.font

    args = ctx.actions.args()
    args.add("--input", source.path)
    args.add("--output", output.path)
    args.add("--browser", ctx.executable._browser.path)
    args.add("--background", "white")
    args.add("--raster")
    args.add("--scale", str(ctx.attr.scale))
    if ctx.attr.aspect_ratio:
        for term in ctx.attr.aspect_ratio:
            args.add("--aspect-ratio", str(term))
    else:
        args.add("--aspect-ratio", "natural")
    if not rendered:
        args.add("--config", theme.config.path)
        args.add("--font", label_font.path)
    if ctx.attr.native:
        args.add("--native")
        args.add("--font-subsetter", ctx.executable._font_subsetter.path)
        args.add("--font-license", theme.font_license.path)
        args.add("--palette", theme.palette.path)
        args.add("--color-scheme", ctx.attr.color_scheme)

    # The render exposes exactly these directories to Chrome through
    # Fontconfig, so no family resolves from the host. Every file in an
    # exposed directory becomes reachable, so each holds one repository-owned
    # family.
    font_files = ctx.files._body_fonts + ctx.files._label_fonts + [label_font]
    font_directories = {}
    for font in font_files:
        font_directories[font.dirname] = None
    for directory in font_directories:
        args.add("--font-directory", directory)

    inputs = [source] + font_files
    if not rendered:
        inputs.append(theme.config)
    if theme.palette:
        inputs.append(theme.palette)

    if ctx.attr.native:
        inputs.append(theme.font_license)

    ctx.actions.run(
        arguments = [args],
        env = {
            "BAZEL_BINDIR": ctx.bin_dir.path,
            # Declared File.path values are relative to the action execroot.
            "JS_BINARY__NO_CD_BINDIR": "1",
        },
        executable = ctx.executable._render,
        inputs = inputs,
        mnemonic = "MermaidWebp",
        outputs = [output],
        progress_message = "Rendering Mermaid WebP %{label}",
        tools = [
            ctx.attr._browser[DefaultInfo].files_to_run,
            ctx.attr._render[DefaultInfo].files_to_run,
        ] + ([ctx.attr._font_subsetter[DefaultInfo].files_to_run] if ctx.attr.native else []),
    )

    return [DefaultInfo(files = depset([output]))]

mermaid_webp = rule(
    implementation = _mermaid_webp_impl,
    doc = "Renders one Mermaid source file to a WebP image a service " +
          "upload endpoint accepts, reusing the maintained SVG render " +
          "contract and encoding the raster through the pinned browser.",
    attrs = {
        "_font_subsetter": attr.label(
            cfg = "exec",
            default = "//tools/mermaid/cmd/subset_font",
            executable = True,
        ),
        "src": attr.label(
            allow_single_file = [".mmd", ".svg"],
            mandatory = True,
            doc = "Mermaid source or a self-contained rendered SVG.",
        ),
        "out": attr.output(
            mandatory = True,
            doc = "Rendered .webp output.",
        ),
        "scale": attr.int(
            default = 1,
            doc = "Raster scale factor. The image is authored at the " +
                  "diagram's natural size and scaled by this factor, so a " +
                  "consumer can request higher pixel density explicitly.",
        ),
        "aspect_ratio": attr.int_list(
            default = [5, 2],
            doc = "Canvas [width, height] ratio, default [5, 2]. Adds " +
                  "theme-colored padding around the scaled diagram without " +
                  "cropping or stretching; empty keeps the natural canvas.",
        ),
        "native": attr.bool(
            default = False,
            doc = "Encode a native SVG using the consumer's palette without SVG post-processing.",
        ),
        "color_scheme": attr.string(
            default = "light",
            values = ["light", "dark"],
            doc = "Color scheme selected from the native palette; dark requires native rendering.",
        ),
        "palette": attr.label(
            allow_single_file = [".json"],
            doc = "Light/dark theme-variable colors for a standalone JSON theme; requires native rendering.",
        ),
        "theme": attr.label(
            allow_files = [".json"],
            default = "//tools/mermaid:theme.json",
            doc = "Bundled MermaidThemeInfo for native rendering, or one JSON " +
                  "configuration file. Diagram directives still override the configuration.",
        ),
        "label_font_license": attr.label(
            allow_single_file = True,
            doc = "License belonging to label_font; required for native rendering with a standalone JSON theme.",
        ),
        "label_font": attr.label(
            allow_single_file = [".ttf"],
            doc = "Optional embedded font for a standalone JSON theme; must match a bundled theme if provided.",
        ),
        "_label_font": attr.label(
            allow_single_file = [".ttf"],
            default = "//tools/mermaid/fonts:ArchitectsDaughter-Regular.ttf",
            doc = "Handwriting face embedded in the rendered document, so the " +
                  "output keeps its measured text metrics without a webfont.",
        ),
        "_body_fonts": attr.label(
            default = "@com_github_liberationfonts_liberation_fonts//:fonts",
            doc = "Pinned fonts the theme falls back to.",
        ),
        "_label_fonts": attr.label(
            default = "//tools/mermaid/fonts:fonts",
            doc = "Pinned handwriting font the theme labels diagrams with.",
        ),
        "_browser": attr.label(
            cfg = "exec",
            default = "@com_google_chrome_headless_shell//:chrome_headless_shell_binary",
            executable = True,
        ),
        "_render": attr.label(
            cfg = "exec",
            default = "//tools/mermaid/cmd/render",
            executable = True,
        ),
    },
)
