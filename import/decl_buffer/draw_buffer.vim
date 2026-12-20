vim9script

var DECL_TYPES: dict<dict<string>> = {
    'go': {
        'p': 'package',
        'i': 'import',
        'I': 'interface',
        'f': 'func',
        'm': 'method',
        't': 'type',
        's': 'struct',
        'c': 'const',
        'v': 'var',
    },
    'py': {
        'f': 'func',
        'C': 'class',
        'c': 'const',
    }
}

var comments_chars: dict<string> = {
    'go': '/',
    'py': '#',
}


export def Draw(calling_bufnr: number, ctx_bufnr: number, lines: list<list<number>>, ext: string): bool
    var last_line = len(getbufline(ctx_bufnr, 1, '$'))
    var text: string
    var addNL: bool = false

    # limit the width of the buffer window
    var buf_width: number = g:vim_gcp_plugin_buff_win_width
    var ext_decsl: dict<string>

    try
        ext_decsl = DECL_TYPES[ext]
    catch
        echohl ErrorMsg
        echom "Unknown file extension received: " .. ext
        echohl None
        return false
    endtry

    for line in lines
        if len(line) != 4
            # received not enough parameters to render the line
            continue
        endif
        var [declChar, lineNo, nameStart, nameEnd] = [nr2char(line[0]), line[1], line[2], line[3]]

        # vim9scripts includes the last index in slices,
        # so we need to exclude that.
        nameEnd -= 1

        # Go ast parser considers character's
        # start position from 1 not from 0
        if ext == "go"
            if nameStart > 0
                nameStart -= 1
            endif
            if nameEnd > 0
                nameEnd -= 1
            endif
        endif
        # array with one element ['var foo = 3']
        # or empty if nothing on the line
        var text_array = getbufline(calling_bufnr, lineNo)
        if len(text_array) == 0
            # skip empty lines
            continue
        endif

        var declName = ext_decsl[declChar]
        var textLine = text_array[0]
        text = declName .. " " .. textLine[nameStart : nameEnd]

        # just print the whole package line
        if declChar == 'p'
            text = textLine
            addNL = true
        # hide imports under ellipsis
        elseif declChar == 'i'
            text = declName .. " ..."
            addNL = true
        endif
        # cleanup the text line from comments and whitespaces
        var com_char: string = comments_chars[ext]
        text = trim(text, ' ' .. com_char)
        if len(text) >= buf_width
            # shortening the line if it is wider than the buffer window
            text = text[ : buf_width - 5] .. "..."
        endif

        appendbufline(ctx_bufnr, '$', text)
        last_line += 1
        # Mark each line with link to the sourcefile.
        # JumpToFunction uses it
        prop_add(last_line, 1, {bufnr: ctx_bufnr, type: 'target_line', id: lineNo})

        if addNL
            # separate the next section with a newline if necessary
            appendbufline(ctx_bufnr, '$', '')
            addNL = false
            last_line += 1
        endif
    endfor
    return true
enddef
