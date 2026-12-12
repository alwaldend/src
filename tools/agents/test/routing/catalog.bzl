"""Expose managed discovery names to the routing test."""

load("//tools/rules_skills/skill:defs.bzl", "SkillsWriteInfo")

def _agents_skill_catalog_impl(ctx):
    entries = ctx.attr.discovery[SkillsWriteInfo].entries
    names = ctx.actions.declare_file(ctx.label.name + ".txt")
    ctx.actions.write(names, "\n".join([entry.name for entry in entries]) + "\n")
    return [DefaultInfo(files = depset([names]))]

agents_skill_catalog = rule(
    implementation = _agents_skill_catalog_impl,
    attrs = {
        "discovery": attr.label(mandatory = True, providers = [SkillsWriteInfo]),
    },
)
