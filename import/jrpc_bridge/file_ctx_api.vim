vim9script

import "../utils/uuidgen.vim" as uuid
import "./bridge.vim"


export def SendFileToParse(calling_buf: number, CallbackFunc: func, refresh: bool = false)
    var filepath = getbufvar(calling_buf, 'filepath')

    var id = uuid.GenerateUuid4()
    # link callback function and the file
    var Callback = (result) => {
            CallbackFunc(calling_buf, result.lines)
        }

    bridge.SendRPCRequest(id, "Plugin.Parse.Go", { filepath: filepath, refresh: refresh }, Callback)
enddef
