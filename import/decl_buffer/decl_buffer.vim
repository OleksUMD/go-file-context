vim9script

import "../jrpc_bridge/file_ctx_api.vim" as jrpc
import '../logging/logger.vim'

export var CTX_BUFF_WIN_ID = -1  # ID of the context tab

var ACTIVE_CTX_BUFFNR = -1  # context buffer displayed on the screen
var FILE_CACHE: dict<list<list<number>>> = {}
var BUF_FILLED: dict<bool> = {}
var CTX_BUFF_FT = 'ft_ctx_buf'  # custom filetype for context buffer
var COMMON_BUF_OPTS: dict<any> = {
    '&buftype': 'nofile',
    '&bufhidden': 'hide',
    '&swapfile': 0,
    '&buflisted': 0,
    '&filetype': CTX_BUFF_FT,
    'is_temp_buff': true,
    'src_bufnr': -1
}
var DECL_TYPES: dict<string> = {
    'p': 'package',
    'i': 'import',
    'I': 'interface',
    'f': 'func',
    'm': 'method',
    't': 'type',
    's': 'struct',
    'c': 'const',
    'v': 'var',
}

if prop_type_get('target_line') == {}
    prop_type_add('target_line', {highlight: 'Normal'})
endif


def FillInBuffer(calling_bufnr: number, lines: list<list<number>>)
    # Convert the server response array into an actual text information and
    # write it to the context buffer
    var log: logger.Logger = logger.GetLogger()
    var buf_variables = getbufvar(calling_bufnr, '')
    var filepath = buf_variables['filepath']
    if !has_key(buf_variables, 'ctx_bufnr')
        log.Error("[FillInBuffer: error] there is no attached context buffer to the file -> {filepath}")
        return
    endif

    var ctx_bufnr = buf_variables['ctx_bufnr']
    BUF_FILLED[filepath] = has_key(BUF_FILLED, filepath) ? BUF_FILLED[filepath] : false
    if !bufloaded(ctx_bufnr)
        log.Error("[FillInBuffer: error] Context buffer is not ready or already filled with data")
        return
    endif
    if  BUF_FILLED[filepath]
        log.Info("[FillInBuffer: info] Context buffer is already filled with data")
        return
    endif

    var last_line = len(getbufline(ctx_bufnr, 1, '$'))
    var text: string
    var addNL: bool = false

    # limit the width of the buffer window
    var buf_width: number = g:vim_gcp_plugin_buff_win_width

    for line in lines
        if len(line) != 4
            # received not enough parameters to render the line
            continue
        endif
        var [declChar, lineNo, nameStart, nameEnd] = [nr2char(line[0]), line[1], line[2], line[3]]

        # Go ast parser considers character's
        # start position from 1 not from 0
        if nameStart > 0
            nameStart = nameStart - 1
        endif
        if nameEnd > 0
            # vim9scripts includes the last index in slices,
            # so we need to exclude that too.
            nameEnd = nameEnd - 2
        endif
        # array with one element ['var foo = 3']
        # or empty if nothing on the line
        var text_array = getbufline(calling_bufnr, lineNo)
        if len(text_array) == 0
            # skip empty lines
            continue
        endif

        var declName = DECL_TYPES[declChar]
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
        text = trim(text, ' /')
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
    # mark the file as processed and ready to display
    BUF_FILLED[filepath] = true
enddef


def CreateNewBuffer(current_bufnr: number): number
    # create context buffer without loading into memory
    var options: dict<any> = BuildBuffOptsFromOrigFile(current_bufnr)
    if empty(options)
        return -1
    endif
    var buf = bufadd('')
    # Set up as a scratch-buffer
    for [key, value] in items(options)
        setbufvar(buf, key, value)
    endfor
    return buf
enddef


def BuildBuffOptsFromOrigFile(curr_bufnr: number): dict<any>
    # Options set to the context buffer.
    return extendnew(
        COMMON_BUF_OPTS,
        {'src_bufnr': curr_bufnr}
    )
enddef


export def SetFileMeta(open_file_bufnr: number): bool
    # Set the necessary parameters to the source file buffer
    # variables storage
    # These parameters are tracked in other places.
    var cur_ft = getbufvar(open_file_bufnr, '&filetype')
    var cur_bt = getbufvar(open_file_bufnr, '&buftype')

    if  index(['nerdtree', CTX_BUFF_FT], cur_ft) != -1 || cur_bt == 'nofile'
        # skip other buffers
        return false
    endif
    var filepath = fnamemodify(bufname(open_file_bufnr), ':p')
    setbufvar(open_file_bufnr, 'filepath', filepath)
    setbufvar(open_file_bufnr, 'win_id', -1)
    setbufvar(open_file_bufnr, 'ctx_bufnr', -1)

    for win_info in getwininfo()
        if win_info.bufnr == open_file_bufnr
            setbufvar(open_file_bufnr, 'win_id', win_info.winid)
            break
        endif
    endfor
    setbufvar(open_file_bufnr, 'meta', true)
    return true
enddef


export def UseFileContext(hidden: bool = true)
    # Starting point for the plugin.
    # If the context buffer is already opened, use it instead.
    # If file just opened it creates the new one(context buffer)
    var current_bufnr = bufnr('%')
    var has_meta: bool = getbufvar(current_bufnr, 'meta', false)
    has_meta = has_meta ? has_meta : SetFileMeta(current_bufnr)

    if !has_meta
        return
    endif

    var ctx_bufnr = getbufvar(current_bufnr, 'ctx_bufnr')
    if CTX_BUFF_WIN_ID != -1 && ctx_bufnr != -1
        # if the context of a current file is already opened
        if ACTIVE_CTX_BUFFNR == ctx_bufnr
            return
        endif
        var filepath = getbufvar(current_bufnr, 'filepath')
        if !has_key(BUF_FILLED, filepath) || !BUF_FILLED[filepath]
            AddContentToCtxWin(current_bufnr)
        endif
        win_execute(CTX_BUFF_WIN_ID, $"buffer {ctx_bufnr}")
        SetupBufferColors()
        # mark that new buffer is an active one
        ACTIVE_CTX_BUFFNR = ctx_bufnr
        return
    endif

    if ctx_bufnr == -1
        ctx_bufnr = AssignNewBufToFile(current_bufnr)
        # Assign the new buffer to the display window
        if CTX_BUFF_WIN_ID != -1 && ctx_bufnr != -1
            AddContentToCtxWin(current_bufnr)
            win_execute(CTX_BUFF_WIN_ID, $'buffer {ctx_bufnr}')
            # mark that new buffer is an active one
            ACTIVE_CTX_BUFFNR = ctx_bufnr
            SetupBufferColors()
            return
        endif
    endif

    if !hidden && ctx_bufnr != -1
        # if ToggleLogWindow switch to ON
        # Fill the buffer with data and display on the screen
        AddContentToCtxWin(current_bufnr)
        ShowCtxWindow(current_bufnr)
    endif
enddef


def AssignNewBufToFile(current_bufnr: number): number
    # this logic triggered when another split with acceptable filetype is
    # opened. Override data in an existing context buffer from another file
    # instead of creating additional one
    # Create buffer template
    var ctx_bufnr = CreateNewBuffer(current_bufnr)
    var log: logger.Logger = logger.GetLogger()
    if ctx_bufnr == -1
        log.Error("[AssignNewBufToFile Error]: Failed Assign Buffer to a File")
        return ctx_bufnr
    endif
    # load in memory
    bufload(ctx_bufnr)
    setbufvar(current_bufnr, 'ctx_bufnr', ctx_bufnr)
    return ctx_bufnr
enddef


def AddContentToCtxWin(current_bufnr: number)
    var filepath = getbufvar(current_bufnr, 'filepath')
    # write some info about sourcefile
    SetCtxMeta(current_bufnr)
    # fill data from the cache or retrieve fresh one from the JRPC server
    if has_key(FILE_CACHE, filepath)
        FillInBuffer(current_bufnr, FILE_CACHE[filepath])
    else
        jrpc.SendFileToParse(current_bufnr, RetrieveCallback)
    endif
enddef


export def ShowCtxWindow(current_bufnr: number)
    # Draw the context buffer on the right side of the screen
    # and move back to the source file
    var curs_pos_win_id = getbufvar(current_bufnr, 'win_id')
    var ctx_bufnr = getbufvar(current_bufnr, 'ctx_bufnr')
    execute $'vertical botright sbuffer {ctx_bufnr}'

    # Fix the width of the buffer
    execute 'vertical resize ' .. g:vim_gcp_plugin_buff_win_width
    setlocal winfixwidth
    set nonu

    CTX_BUFF_WIN_ID = win_getid()
    ACTIVE_CTX_BUFFNR = ctx_bufnr
    # Return to the window with original file
    SetupBufferColors()
    win_gotoid(curs_pos_win_id)
enddef


def SetCtxMeta(current_bufnr: number)
    # get an absolute path of the origin file
    var ctx_bufnr = getbufvar(current_bufnr, 'ctx_bufnr')
    var filepath = getbufvar(current_bufnr, 'filepath')

    setbufline(ctx_bufnr, 1, filepath)
    setbufline(ctx_bufnr, 2, '')
enddef


def RefreshCallback(calling_bufnr: number, lines: list<list<number>>)
    # Callback on save(:w) but not on save-quit(:wq)
    var buf_variables = getbufvar(calling_bufnr, '')
    var log: logger.Logger = logger.GetLogger()
    if !has_key(buf_variables, 'ctx_bufnr')
        log.Error("[Refresh: error] There is no attached context buffer to the file")
        return
    endif
    var ctx_bufnr = buf_variables['ctx_bufnr']
    var filepath = buf_variables['filepath']
    deletebufline(ctx_bufnr, 3, '$')
    if has_key(BUF_FILLED, filepath)
        remove(BUF_FILLED, filepath)
    endif
    FILE_CACHE[filepath] = lines
    if CTX_BUFF_WIN_ID != -1
        FillInBuffer(calling_bufnr, lines)
    endif
enddef


def RetrieveCallback(calling_bufnr: number, lines: list<list<number>>)
    # Callback if a file has not been opened before
    var log: logger.Logger = logger.GetLogger()
    var buf_variables = getbufvar(calling_bufnr, '')
    if !has_key(buf_variables, 'ctx_bufnr')
        log.Error("[Retrieve: error] There is no attached context buffer to the file")
        return
    endif
    var ctx_bufnr = buf_variables['ctx_bufnr']
    var filepath = buf_variables['filepath']
    FillInBuffer(calling_bufnr, lines)
    FILE_CACHE[filepath] = lines
enddef


export def RefreshContext()
    var log: logger.Logger = logger.GetLogger()
    var calling_bufnr = bufnr('%')
    var buf_variables = getbufvar(calling_bufnr, '')
    if !has_key(buf_variables, 'ctx_bufnr')
        log.Error("[Refresh: error] There is no attached context buffer to the file")
        return
    endif
    jrpc.SendFileToParse(calling_bufnr, RefreshCallback, true)
enddef


export def CloseBuffCtxWindow()
    if CTX_BUFF_WIN_ID != -1
        win_execute(CTX_BUFF_WIN_ID, 'close')
        CTX_BUFF_WIN_ID = -1
    endif
enddef


export def JumpToFunction(go_to_bufnr: number)
    var cur_line = line('.')
    # prop_list returns list of dictionaries
    # attacheed to the line
    var props = prop_list(cur_line, {type: 'target_line'})

    if empty(props)
        echo "Line to jump has not been found"
        return
    endif

    var go_to_lnum = props[0].id

    # Find window with an origin file
    var go_to_win_ids = win_findbuf(go_to_bufnr)

    # If a window with the origin file exists
    if !empty(go_to_win_ids)
        # go to the origin file
        win_gotoid(go_to_win_ids[0])
        # go to the line in the origin file
        exe $":" .. go_to_lnum
        normal! zz
    else
        echo "Target window has not been found"
    endif
enddef


def SetupBufferColors()
  highlight default DeclTypeCol ctermfg=LightMagenta guifg=LightMagenta
  highlight default DeclNameCol ctermfg=LightCyan guifg=LightCyan

  if CTX_BUFF_WIN_ID != -1
    win_execute(CTX_BUFF_WIN_ID, [
      'setlocal filetype=myplugin_output',
      'syntax clear',
      'syntax match DeclTypeCol /^.\{-}\ze\(\t\|\s\{1,}\)/',
      'syntax match DeclNameCol /\(\t\|\s\{1,}\)\zs.*$/',
    ])
  endif
enddef
