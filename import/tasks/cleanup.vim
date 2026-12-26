vim9script

export var GARBAGE: dict<number> = {}

export def GarbageCollector(timer_id: number)
    if empty(GARBAGE)
        return
    endif
    var gbgClone = copy(GARBAGE)
    for [filepath, ctx_bufnr] in items(gbgClone)
        try
            execute ":bw " .. ctx_bufnr
            remove(GARBAGE, filepath)
        catch
            echohl ErrorMsg
            echom $"[GC Context Buffer Err]: '{filepath}'[{ctx_bufnr}] || {v:exception}"
            echohl None
        endtry
    endfor
    return
enddef
