vim9script

if v:version < 902
    var major: number = v:version / 100
    var minor: number = v:version % 100
    var patch: number = v:versionlong % 10000
    var current_version: string = printf("%d.%d.%04d", major, minor, patch)
    echo printf(
        'The Vim GCP+ plugin requires Vim version 9.2 or higher. The current Vim version is %s',
        current_version
    )
    finish
endif

if !exists('g:vim_gcp_plugin_enabled') || !g:vim_gcp_plugin_enabled
    finish
endif

if !exists('g:vim_gcp_plugin_buff_win_width')
    g:vim_gcp_plugin_buff_win_width = 40
endif

if !exists('g:vim_gcp_plugin_show_tip')
    g:vim_gcp_plugin_show_tip = 1
endif

if !exists('g:vim_gcp_plugin_tip_timeout')
    g:vim_gcp_plugin_tip_timeout = 3
endif

if !exists('g:vim_gcp_plugin_show_pro_tip')
    g:vim_gcp_plugin_show_pro_tip = 0
endif

if !exists('g:vim_gcp_plugin_log_level')
    g:vim_gcp_plugin_log_level = 'error'
endif

if !exists('g:vim_gcp_show_server_logs')
    g:vim_gcp_show_server_logs = 0
endif

g:vim_gcp_plugin_supported_exts = ['go', 'py']

import 'jrpc_bridge/bridge.vim' as jrpc
import 'decl_buffer/cmds.vim' as ctx_buf_cmds

# command groups for working with the File Context Plugin
augroup GlobalFileContextPlugin
    autocmd!
    autocmd BufRead,BufNewFile * ctx_buf_cmds.SetupPluginForBuffer()

    autocmd VimEnter * ctx_buf_cmds.SetupPluginForBuffer()
augroup END

augroup FileContextCleanup
    autocmd!
    autocmd VimLeavePre * jrpc.StopJob()
augroup END

augroup MyPluginSaveTracker
    autocmd!
    autocmd QuitPre * ctx_buf_cmds.SetExiting(true)

    autocmd BufWritePost * ctx_buf_cmds.OnSaveHook()

    autocmd WinEnter,BufEnter * ctx_buf_cmds.SetExiting(false)
augroup END

augroup ContextLogViewerSetup
    autocmd!
    autocmd FileType ft_ctx_buf ctx_buf_cmds.SetupCtxBufferBehavior()
augroup END

call ctx_buf_cmds.SetupCommands()
command! -narg=* RebuildGCPServer call gcp_server#build#run(<f-args>)
