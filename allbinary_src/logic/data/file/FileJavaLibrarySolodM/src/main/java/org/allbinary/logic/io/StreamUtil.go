//
// AllBinary Open License Version 1
// Copyright (c) 2011 AllBinary
// 
// By agreeing to this license you and any business entity you represent are
// legally bound to the AllBinary Open License Version 1 legal agreement.
// 
// You may obtain the AllBinary Open License Version 1 legal agreement from
// AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// 
// Created By: Travis Berthelot
//   
// Generated Code Do Not Modify
// jpackage org.allbinary.logic.io

// jclass StreamUtil extends Object
// jfield StreamUtil logUtil
var StreamUtil__sinit int64 = 0
var StreamUtil__sv_instance int64 = 0
func StreamUtil__sget_instance() int64 {
    StreamUtil__clinit()
    return StreamUtil__sv_instance
    return 0
}
func StreamUtil__sset_instance(v int64) int64 {
    StreamUtil__clinit()
    StreamUtil__sv_instance = v
    return v
    return 0
}
func StreamUtil__clinit() int64 {
    if (StreamUtil__sinit != 0) {
        return 0
    }
    StreamUtil__sinit = 1
    Object__clinit()
    StreamUtil__sv_instance = StreamUtil__new_0()
    return 0
    return 0
}
func StreamUtil__initFields(this int64) int64 {
    StreamUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func StreamUtil__s_getInstance_0() int64 {
    StreamUtil__clinit()
        return StreamUtil__sget_instance()
    return 0
    return 0
}
func StreamUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    StreamUtil__initFields(this)
    return 0
    return 0
}
func StreamUtil__new_0() int64 {
    StreamUtil__clinit()
    var this int64 = jnew(jcid_StreamUtil, jsize_StreamUtil)
    _ = this
    StreamUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func StreamUtil__m_get_3__pOOA(this int64, p_inputStream int64, p_outputStream int64, p_buffer int64) int64 {
    var l_inputStream int64 = p_inputStream
    _ = l_inputStream
    var l_outputStream int64 = p_outputStream
    _ = l_outputStream
    var l_buffer int64 = p_buffer
    _ = l_buffer
        var l_len int64 = 0
        _ = l_len
        for jt(1) {
            l_len = jm_read_3__hAII(l_inputStream, l_buffer, 0, jr_alen(l_buffer))
            if (jexc != 0) {
    break
    }
            if jt(jb(l_len != (-1))) {
            } else {
                break
            }
            jm_write_3__hAII(l_outputStream, l_buffer, 0, l_len)
            if (jexc != 0) {
    break
    }
        }
        if (jexc != 0) {
    return 0
    }
        return l_outputStream
    return 0
    return 0
}
func StreamUtil__m_getByteArray_3__pOOA(this int64, p_inputStream int64, p_outputStream2 int64, p_byteArray int64) int64 {
    var l_inputStream int64 = p_inputStream
    _ = l_inputStream
    var l_outputStream2 int64 = p_outputStream2
    _ = l_outputStream2
    var l_byteArray int64 = p_byteArray
    _ = l_byteArray
        var l_outputStream int64 = l_outputStream2
        _ = l_outputStream
        for {
            jm_get_3__hOOA(this, l_inputStream, l_outputStream, l_byteArray)
            if (jexc != 0) {
    break
    }
            return jm_toByteArray_0(l_outputStream)
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jthrow(l_e)
            if (jexc != 0) {
    return 0
    }
        }
        {
            var jsave_N69233 int64 = jexc
_ = jsave_N69233
            jexc = 0
            jm_close_1__hO__xByteArrayOutputStream(this, l_outputStream)
            if (jexc != 0) {
    return 0
    }
            if (jexc == 0) {
    jexc = jsave_N69233
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func StreamUtil__m_close_1__pO(this int64, p_closeable int64) int64 {
    var l_closeable int64 = p_closeable
    _ = l_closeable
        for {
            if jt(jb(l_closeable != 0)) {
                jm_close_0(l_closeable)
                if (jexc != 0) {
    break
    }
            }
            return 1
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(StreamUtil__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_CLOSE(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
            return 0
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

