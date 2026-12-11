vim9script

import 'utils/popup.vim' as utils

var COMMON_POPUP_BUFVARS = {
    '&buftype': 'nofile',
    '&bufhidden': 'wipe',
    '&swapfile': 0,
    '&buflisted': 0
}


def GetCurLineProps(): list<dict<any>>
    # On actions inside tip popup
    var cur_line = line('.')
    # prop_list returns list of dictionaries
    # attacheed to the line
    return prop_list(cur_line, {type: 'target_line'})
enddef


def OpenAdvancedPopup(target_bufnr: number)

    var props = GetCurLineProps()
    if empty(props)
        echo "No source info to show"
        return
    endif

    var target_lnum = props[0].id

    # Take 11 lines(current line + 10 additional lines) from the original file
    var code_text = getbufline(target_bufnr, target_lnum, target_lnum + 10)
    var popup_bufvars = extendnew(
        COMMON_POPUP_BUFVARS,
        {'&filetype': getbufvar(target_bufnr, '&filetype')}
    )

    var options = {
        title: ' Source | Use j/k/h/l to scroll, Esc/x to exit.|', # Pop-up header
        close: 'button',            # For mouse click only
        scrollbar: true,            # Scrollbar
        minwidth: 45,
        maxwidth: 60,
        maxheight: 8,
        minheight: 2,
        filter: AdvancedPopupFilter(code_text),
        mousemarked: true,
    }

    var popup_id = utils.CreatePopupBuffer(code_text, popup_bufvars, options)
enddef


def AdvancedPopupFilter(original_code: list<string>): func
    var current_leftcol: number = 0

    def Filter(winid: number, key: string): bool
        # Scroll up +1 line
        var popup_buf_id = winbufnr(winid)
        if key == 'j'
            var pos = popup_getpos(winid)
            popup_setoptions(winid, {firstline: pos.firstline + 1})
            return true

        # Scroll down +1 line
        elseif key == 'k'
            var pos = popup_getpos(winid)
            if pos.firstline > 1
                popup_setoptions(winid, {firstline: pos.firstline - 1})
            endif
            return true

        # Horizontal scroll to left
        elseif key == 'l'
            current_leftcol += 3
            # Modify code and shift to left
            var shifted_code = copy(original_code)->map((_, line) => line[current_leftcol :])
            setbufline(popup_buf_id, 1, shifted_code)
            return true

        # Horizontal scroll to right
        elseif key == 'h'
            # Modify code and shift to right
            if current_leftcol > 0
                current_leftcol = max([0, current_leftcol - 3])
                var shifted_code = copy(original_code)->map((_, line) => line[current_leftcol :])
                setbufline(popup_buf_id, 1, shifted_code)
            endif
            return true

        # Close on 'x' and Escape
        elseif key == 'x' || key == "\<Esc>"
            popup_close(winid)
            return true
        endif

        # Ignore everything else
        return false
    enddef
    return Filter
enddef


def TipPopupFilter(target_bufnr: number): func
    def Filter(winid: number, key: string): bool
        # Press Space to hide small pop-up and open
        # bigger one for more details
        if key == ' ' && g:vim_gcp_plugin_show_pro_tip
            popup_hide(winid)
            OpenAdvancedPopup(target_bufnr)
            return true
        endif
        return false
    enddef
    return Filter
enddef


export def OpenTipPopup(target_bufnr: number)
    if !g:vim_gcp_plugin_show_tip
        return
    endif

    var props = GetCurLineProps()

    if empty(props)
        echo "No source info to show"
        return
    endif
    var target_lnum = props[0].id

    # Retrieve text from original file to use as a tip
    var code_text = getbufline(target_bufnr, target_lnum, target_lnum + 3)
    add(code_text, '...')

    # Syntax according to the original filetype
    var popup_bufvars = extendnew(
        COMMON_POPUP_BUFVARS,
        {'&filetype': getbufvar(target_bufnr, '&filetype')}
    )

    var ttl: number = g:vim_gcp_plugin_tip_timeout * 1000
    var title: string = ' Source Code '
    if g:vim_gcp_plugin_show_pro_tip
        title ..= '| Press Space to unfold'
    endif
    var options = {
        title: title,
        time: ttl,
        scrollbar: false,
        minwidth: 40,
        maxwidth: 40,
        maxheight: 5,
        minheight: 5,
        filter: TipPopupFilter(target_bufnr),
    }

    var popup_id = utils.CreatePopupBuffer(code_text, popup_bufvars, options)
enddef
