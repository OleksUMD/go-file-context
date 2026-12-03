vim9script

if !exists('g:go_decl_plugin_enabled') || !g:go_decl_plugin_enabled
    finish
endif

import 'jrpc_bridge/bridge.vim' as jrpc
import 'decl_buffer/cmds.vim' as ctx_buf_cmds

g:file_ctx_plugin_supported_exts = ['go']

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
