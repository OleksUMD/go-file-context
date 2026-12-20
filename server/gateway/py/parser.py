import argparse
import ast
import json
import sys
import os

classType = ord('C')
funcType = ord('f')
constType = ord('c')



def file_parser(path: str) ->list[tuple[int, 4]]:
    result: list[tuple[int, 4]] = []
    with open(path) as f:
        tree = ast.parse(f.read(), path)

        for decl in tree.body:
            line: tuple
            nameEnd = 0
            nameStart = 0
            match decl:
                case ast.Assign():
                    kind = constType
                    if not decl.targets:
                        continue
                    targets = decl.targets[0]
                    if isinstance(targets, ast.Name):
                        nameEnd = len(targets.id)
                    elif isinstance(targets, ast.Tuple):
                        for targ in targets.elts:
                            line = (kind, decl.lineno, targ.col_offset, len(targ.id) + targ.col_offset)
                            result.append(line)
                        continue
                    else:
                        continue
                case ast.ClassDef():
                    kind = classType
                    nameStart = len("class ")
                    nameEnd = nameStart + len(decl.name)
                case ast.FunctionDef():
                    kind = funcType
                    nameStart = len("def ")
                    nameEnd = nameStart + len(decl.name)
                case _:
                    continue
            line = (kind, decl.lineno, nameStart, nameEnd)
            if line and len(line) == 4:
                result.append(line)

    return result


arg_parser = argparse.ArgumentParser("Python file parser")
arg_parser.add_argument("filepath", type=str)

if __name__ == "__main__":
    args = arg_parser.parse_args(sys.argv[1:])
    if not args.filepath or not os.path.exists(args.filepath):
        raise ValueError(f"File does not exists at this path or was not provided at all: {args.filepath}")
    result = file_parser(args.filepath)
    print(json.dumps(result))
