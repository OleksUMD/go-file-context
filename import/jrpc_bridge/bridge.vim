vim9script

import "../utils/uuidgen.vim" as uuid
import '../logging/logger.vim'

var JOB: job = null_job
var CHANNEL_ID: channel = null_channel
var CALLBACKS: dict<func> = {}


def ValidateResponse(msg: string): dict<any>
    var response: dict<any> = json_decode(msg)
    var log: logger.Logger = logger.GetLogger()
    if has_key(response, 'error') && !empty(response.error)
        log.Error( $"[RPC Error]: {response.error.message}")
        return {}
    endif

    if !has_key(response, 'id') || !has_key(response, 'result')
        log.Error($"[RPC Error]: Invalid server response format -> {msg}")
        return {}
    endif

    var rpc_id = $"{response.id}"
    if !uuid.IsValidUuid4(rpc_id)
        log.Error("[RPC Error]: RPC Server sent invalid uuid ID")
        return {}
    endif

    if !has_key(CALLBACKS, rpc_id)
        log.Error("[Callback Error]: There is no callback for the ID -> {response.id}")
        return {}
    endif

    return response
enddef


# Channel response processor
def OnChannelMessage(ch: channel, msg: string)
    var response = ValidateResponse(msg)
    if empty(response)
        return
    endif

    var CallbackFunc = CALLBACKS[response.id]

    CallbackFunc(response.result)
    remove(CALLBACKS, response.id)
enddef


export def StartJob()

    if job_status(JOB) == 'run'
        return
    endif

    var log: logger.Logger = logger.GetLogger()
    var binary_path = ''
    # find path to the server executable
    if exists('g:jrpc_server_binary_path')
        binary_path = expand(g:jrpc_server_binary_path)
    else
        var plugin_root = expand('<script>:p:h:h:h')
        var platform_exec = has('win32') || has('win64') ? '.exe' : ''
        binary_path = plugin_root .. '/bin/jrpc_server' .. platform_exec
    endif

    if !executable(binary_path)
        log.Error("[Server Error]: Go server executable not found! '{binary_path}'")
        return
    endif

    var jobOptions: dict<any> = {
        mode: 'nl',
        drop: 'never',
        err_io: 'null',
        out_cb: OnChannelMessage
    }

    # start server
    JOB = job_start([binary_path], jobOptions)
    CHANNEL_ID = job_getchannel(JOB)
enddef


export def StopJob()
    # Check if job exists and running
    if JOB != null_job && job_status(JOB) == 'run'
        # job_stop sends SIGTERM to the server process
        job_stop(JOB)
    endif
enddef


export def SendRPCRequest(id: string, method: string, params: dict<any>, Callback: func)
    # :id: is a valid UUIDv4 string
    # :method: is a function that exists on the server side
    # :params: is what the function is expected as incoming arguments
    # :Callback: is a function to process the response from JRPC server
    var log: logger.Logger = logger.GetLogger()

    if CHANNEL_ID == null_channel || ch_status(CHANNEL_ID) != 'open'
        log.Error("[RPC Error]: RPC channel is not open")
        return
    endif

    if !uuid.IsValidUuid4(id)
        log.Error("[RPC Error]: RPC emmiter recieved invalid uuid ID")
        return
    endif

    var request: dict<any> = {
        jsonrpc: "2.0",
        method: method,
        params: params,
        id: id
    }
    var payload: string = json_encode(request) .. "\n"
    ch_sendraw(CHANNEL_ID, payload)
    # track each request to server by an uuidv4 ID
    CALLBACKS[id] = Callback
enddef


export def GetJobInfo(): dict<any>
    return job_info(JOB)
enddef
