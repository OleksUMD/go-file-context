vim9script

import '../jrpc_bridge/bridge.vim' as jrpc
import "./decl_buffer.vim"
import "./popup.vim"
import '../logging/logger.vim'

var IS_TOGGLE_ON: bool = false
var IS_ON_CONTEXT: bool = false
var IS_EXITING: bool = false
export var SUPPORTED_EXTS = ['go']

export def SetExiting(val: bool)
    IS_EXITING = val
enddef

export def ToggleCtxBufWindow()
    # <leader>l to turn on/off context menu
    if IS_TOGGLE_ON
        IS_TOGGLE_ON = false
        decl_buffer.CloseBuffCtxWindow()
    else
        IS_TOGGLE_ON = true
        decl_buffer.UseFileContext(false)
    endif
enddef


export def SwitchToContext()
    # <leader>f to move to the context menu window and backwards
    if decl_buffer.CTX_BUFF_WIN_ID == -1
        echo "Can not switch to the undfined window."
        return
    endif
    if IS_ON_CONTEXT
        IS_ON_CONTEXT = false
        #win_gotoid(decl_buffer.LNK_SOURCE_BUFF_WIN_ID)
    else
        IS_ON_CONTEXT = true
        win_gotoid(decl_buffer.CTX_BUFF_WIN_ID)
    endif
enddef

export def SetupLogger(): logger.Logger
    var log_level = get(g:, 'file_ctx_plugin_log_level', 'error')
    var log: logger.Logger = logger.Logger.new(log_level)
    logger.SetLogger(log)
    return log
enddef


def IsSupported(): bool
    var ext = expand('%:e')
    var exts = get(g:, 'file_ctx_plugin_supported_exts', [])
    var ft = &filetype

    if !empty(ext) && index(exts, ext) >= 0
        return true
    endif

    return false
enddef


export def SetupPluginForBuffer()
    if get(b:, 'did_ft_context_plugin', false)
        return
    endif

    if !IsSupported()
        return
    endif

    var log: logger.Logger = SetupLogger()

    b:did_ft_context_plugin = true

    jrpc.StartJob()
    log.Debug("Job started", jrpc.GetJobInfo())

    augroup FileContextSwitch
        autocmd! * <buffer>
        autocmd BufEnter <buffer> decl_buffer.UseFileContext()
    augroup END

    nnoremap <buffer> <leader>l <scriptcmd>ToggleCtxBufWindow()<CR>
    nnoremap <buffer> <leader>f <scriptcmd>SwitchToContext()<CR>

    if exists("b:undo_ft_ctx_plugin")
        b:undo_ft_ctx_plugin ..= " | nunmap <buffer> <leader>l"
    else
        b:undo_ft_ctx_plugin = "nunmap <buffer> <leader>l"
    endif
enddef


export def OnSaveHook()
    if IS_EXITING
        return
    endif

    if !IsSupported()
        return
    endif

    decl_buffer.RefreshContext()

enddef


def QuitVimOnLastCtxBuffer()
    # Quit vim if the buffer context window is the last one
    if winnr('$') == 1
        q
        return
    endif
enddef


export def SetupCtxBufferBehavior()
    nnoremap <buffer> <silent> <CR> <ScriptCmd>decl_buffer.JumpToFunction(b:src_bufnr)<CR>
    nnoremap <buffer> <silent> q <ScriptCmd>ToggleCtxBufWindow()<CR>
    augroup QuitOnLastWindow
        autocmd! * <buffer>
        autocmd BufEnter <buffer> QuitVimOnLastCtxBuffer()
    augroup END

    autocmd! CursorHold <buffer> popup.OpenTipPopup(b:src_bufnr)
enddef
