vim9script


export def CreatePopupBuffer(content: list<string>, vars: dict<any>, cust_opts: dict<any>): number
    var popup_buf = bufadd('')
    # load it into a memory
    bufload(popup_buf)

    # Set up as a scratch-buffer
    for [key, value] in items(vars)
        setbufvar(popup_buf, key, value)
    endfor

    # Write Content to the popup
    setbufline(popup_buf, 1, content)

    # Pop-up default configurations
    var options = {
        line: 'cursor+1',
        col: &columns,
        pos: 'topright',
        title: 'Popup Title',       # Pop-up header
        scrollbar: false,           # Scrollbar
        moved: 'any',               # Close on any cursor movement
        wrap: false,                # Do not transfer text to another line
        minwidth: 45,
        maxwidth: 60,
        maxheight: 8,
        minheight: 2,
        highlight: 'PmenuSel',      # Pop-up background color
        border: [],                 # Frame around pop-up dialog
        mousemarked: true,
    }
    extend(options, cust_opts)

    var popup_id = popup_create(popup_buf, options)
    return popup_id
enddef
