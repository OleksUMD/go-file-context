" legacy syntax is used for at least check the version so the command in
" .vimrc does not fail on runtime

if v:version < 902
    let major: number = v:version / 100
    let minor: number = v:version % 100
    let patch: number = v:versionlong % 10000
    let current_version: string = printf("%d.%d.%04d", major, minor, patch)
    echo printf(
        'The Vim GCP+ plugin requires Vim version 9.2 or higher. The current Vim version is %s',
        current_version
    )
    finish
endif

let s:root = expand('<sfile>:p:h:h:h')


function! gcp_server#build#run(...) abort
  call mkdir(s:root . '/bin', 'p')
  let l:old = $CGO_ENABLED
  let $CGO_ENABLED = '0'
  try
    if has('win32')
      let l:cmd = 'go -C ' . shellescape(s:root . '/file_parser')
            \ . ' build -o ../bin/jrpc_server.exe ./cmd'
    else
      let l:cmd = 'make -C ' . shellescape(s:root) . ' build'
    endif
    let l:out = system(l:cmd)
  finally
    if empty(l:old)
      unlet $CGO_ENABLED
    else
      let $CGO_ENABLED = l:old
    endif
  endtry
  if v:shell_error
    echohl ErrorMsg
    echom 'go-file-context build failed: ' . l:out
    echohl None
  endif
endfunction
