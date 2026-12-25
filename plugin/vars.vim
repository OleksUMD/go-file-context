vim9script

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

if !exists('g:vim_gcp_plugin_max_parsers')
    g:vim_gcp_plugin_max_parsers = 6
endif

if !exists('g:vim_gcp_show_server_logs')
    g:vim_gcp_show_server_logs = 1
endif

if !exists('g:vim_gcp_plugin_log_level')
    g:vim_gcp_plugin_log_level = 'error'
endif

if !exists('g:vim_gcp_plugin_log_format')
    g:vim_gcp_plugin_log_format = 'text'
endif

if !exists('g:vim_gcp_plugin_log_output')
    g:vim_gcp_plugin_log_output = 'file'
endif

if !exists('g:vim_gcp_plugin_log_max_filesize')
    g:vim_gcp_plugin_log_max_filesize = 10
endif

if !exists('g:vim_gcp_plugin_log_max_lifespan')
    g:vim_gcp_plugin_log_max_lifespan = 30
endif

if !exists('g:vim_gcp_plugin_log_backup_count')
    g:vim_gcp_plugin_log_backup_count = 5
endif

g:vim_gcp_plugin_supported_exts = ['go', 'py']
