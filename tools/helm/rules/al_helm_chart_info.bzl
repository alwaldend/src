AlHelmChartInfo = provider(
    fields = {
        "source": "Chart sources (PackageFilegroupInfo, optional)",
        "package": "The chart's own .tgz file, or None for unpackaged targets",
        "deps": "Direct chart dependency targets (depset of Target)",
        "files_info": "Chart file structure (PackageFilesInfo)",
    },
    doc = "Information about a helm chart",
)
