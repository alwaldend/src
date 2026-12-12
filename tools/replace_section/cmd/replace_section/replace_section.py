import argparse
import pathlib
import shutil
import sys
import tempfile
import typing

SECTION_START = "START"
SECTION_END = "END"


def replace_section(
    lines: typing.Iterable[str], section: str, replacement: str
) -> typing.Generator[str, None, None]:
    start = f"{section} {SECTION_START}"
    end = f"{section} {SECTION_END}"
    found_start = False
    for line in lines:
        start_present = start in line
        end_present = end in line
        if start_present and end_present:
            raise Exception(
                f"both start '{start}' and end '{end}' are present"
            )
        elif start_present and found_start:
            raise Exception(f"duplicate start: {start}")
        elif end_present and not found_start:
            raise Exception(f"end '{end}' before the start '{start}'")
        elif start_present:
            found_start = True
            yield line
            continue
        elif end_present:
            yield replacement
            yield "\n"
            yield line
            found_start = False
            continue
        elif found_start:
            continue
        else:
            yield line
    if found_start:
        raise ValueError(f"missing closing marker: {end}")


def replace_section_in_file(
    file_path: str, section: str, replacement: str
) -> None:
    file = pathlib.Path(file_path)
    with tempfile.TemporaryDirectory(dir=file.parent) as temp_dir:
        temp_file = pathlib.Path(temp_dir, "temp.txt")
        with temp_file.open("a") as temp_file_obj, file.open("r") as file_obj:
            for line in replace_section(file_obj, section, replacement):
                temp_file_obj.write(line)
        shutil.copymode(file, temp_file)
        temp_file.replace(file)


def output_replacement_in_file(
    file_path: str, section: str, replacement: str
) -> None:
    with open(file_path, "r") as file_obj:
        for line in replace_section(file_obj, section, replacement):
            print(line, end="")


def main(args: typing.Sequence[str] = ()) -> int:
    parser = argparse.ArgumentParser(
        description="Replace a section in a file",
    )
    parser.add_argument("-s", "--section", required=True, help="section name")
    parser.add_argument(
        "-i",
        "--in-place",
        action=argparse.BooleanOptionalAction,
        help="edit files in-place",
    )
    parser.add_argument("-r", "--replacement", help="section replacement")
    parser.add_argument("-f", "--replacement-file", help="replacement file")
    parser.add_argument("files", nargs="+", help="file paths")
    args_parsed = parser.parse_args(args)
    replacement = (
        args_parsed.replacement
        or pathlib.Path(args_parsed.replacement_file).read_text()
    )
    if not replacement:
        raise Exception("missing both --replacement and --replacement-file")
    for file in args_parsed.files:
        if args_parsed.in_place:
            replace_section_in_file(file, args_parsed.section, replacement)
        else:
            output_replacement_in_file(file, args_parsed.section, replacement)
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
