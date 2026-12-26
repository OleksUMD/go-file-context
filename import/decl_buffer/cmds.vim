vim9script

import '../jrpc_bridge/bridge.vim' as jrpc
import "./decl_buffer.vim"
import "./popup.vim"
import '../logging/logger.vim'
import '../tasks/cleanup.vim'


var IS_TOGGLE_ON: bool = false
var IS_EXITING: bool = false
var CRON_TASKS: number = -1

const MIN_BUFF_WIDTH: number = 40
const MAX_BUFF_WIDTH: number = 120

var buf_width: number = g:vim_gcp_plugin_buff_win_width
if buf_width < MIN_BUFF_WIDTH || buf_width > MAX_BUFF_WIDTH
    g:vim_gcp_plugin_buff_win_width = 40
endif

export def SetExiting(val: bool)
    if val
        decl_buffer.AddCxtBufToGarbage(bufnr("%"))
    endif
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
    win_gotoid(decl_buffer.CTX_BUFF_WIN_ID)
enddef


export def SetupLogger(): logger.Logger
    var log_level = get(g:, 'vim_gcp_plugin_log_level', 'error')
    var log: logger.Logger = logger.Logger.new(log_level)
    logger.SetLogger(log)
    return log
enddef


def IsSupported(): bool
    var ext = expand('%:e')
    var exts = get(g:, 'vim_gcp_plugin_supported_exts', [])
    var ft = &filetype

    if !empty(ext) && index(exts, ext) >= 0
        return true
    endif

    return false
enddef


export def SetupPluginForBuffer()
    if get(b:, 'vim_gcp_plugin_loaded', false)
        return
    endif

    if !IsSupported()
        return
    endif

    var log: logger.Logger = SetupLogger()

    b:vim_gcp_plugin_loaded = true

    jrpc.StartJob()
    log.Debug("Job started", jrpc.GetJobInfo())

    augroup FileContextSwitch
        autocmd! * <buffer>
        autocmd BufEnter <buffer> decl_buffer.UseFileContext()
    augroup END


    if exists("b:vim_gcp_plugin_undo")
        b:vim_gcp_plugin_undo ..= " | nunmap <buffer> <leader>l"
    else
        b:vim_gcp_plugin_undo = "nunmap <buffer> <leader>l"
    endif
    timer_start(2000, cleanup.GarbageCollector, {repeat: -1})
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
        if CRON_TASKS != -1
            timer_stop(CRON_TASKS)
        endif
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

export def SetupCommands()
    command! ToggleContext call ToggleCtxBufWindow()
    command! JumpToContext call SwitchToContext()

    nnoremap <leader>l :ToggleContext<CR>
    nnoremap <leader>j :JumpToContext<CR>
enddef
