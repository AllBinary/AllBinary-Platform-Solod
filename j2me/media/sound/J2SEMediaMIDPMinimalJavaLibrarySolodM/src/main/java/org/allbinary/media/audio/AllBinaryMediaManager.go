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
// jpackage org.allbinary.media.audio

// jclass AllBinaryMediaManager extends Object
var AllBinaryMediaManager__sinit int64 = 0
var AllBinaryMediaManager__sv_THIS int64 = 0
func AllBinaryMediaManager__sget_THIS() int64 {
    AllBinaryMediaManager__clinit()
    return AllBinaryMediaManager__sv_THIS
    return 0
}
func AllBinaryMediaManager__sset_THIS(v int64) int64 {
    AllBinaryMediaManager__clinit()
    AllBinaryMediaManager__sv_THIS = v
    return v
    return 0
}
var AllBinaryMediaManager__sv_CREATE_PLAYER int64 = 0
func AllBinaryMediaManager__sget_CREATE_PLAYER() int64 {
    AllBinaryMediaManager__clinit()
    return AllBinaryMediaManager__sv_CREATE_PLAYER
    return 0
}
func AllBinaryMediaManager__sset_CREATE_PLAYER(v int64) int64 {
    AllBinaryMediaManager__clinit()
    AllBinaryMediaManager__sv_CREATE_PLAYER = v
    return v
    return 0
}
func AllBinaryMediaManager__clinit() int64 {
    if (AllBinaryMediaManager__sinit != 0) {
        return 0
    }
    AllBinaryMediaManager__sinit = 1
    Object__clinit()
    AllBinaryMediaManager__sv_THIS = jr_literal(&jls_01e39a645ae0, "AllBinaryMediaManagerPC")
    AllBinaryMediaManager__sv_CREATE_PLAYER = jr_literal(&jls_ac36055dffb0, "createPlayer")
    return 0
    return 0
}
func AllBinaryMediaManager__initFields(this int64) int64 {
    return 0
    return 0
}
func AllBinaryMediaManager__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AllBinaryMediaManager__initFields(this)
    return 0
    return 0
}
func AllBinaryMediaManager__new_0() int64 {
    AllBinaryMediaManager__clinit()
    var this int64 = jnew(jcid_AllBinaryMediaManager, jsize_AllBinaryMediaManager)
    _ = this
    AllBinaryMediaManager__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AllBinaryMediaManager__s_isMuted_0() int64 {
    AllBinaryMediaManager__clinit()
        return 0
    return 0
    return 0
}
func AllBinaryMediaManager__s_setMuted_1__pZ(p_aMuted int64) int64 {
    AllBinaryMediaManager__clinit()
    var l_aMuted int64 = p_aMuted
    _ = l_aMuted
    return 0
    return 0
}
func AllBinaryMediaManager__s_update_0() int64 {
    AllBinaryMediaManager__clinit()
        return 1
    return 0
    return 0
}
func AllBinaryMediaManager__s_init_1__pO(p_soundsFactoryInterface int64) int64 {
    AllBinaryMediaManager__clinit()
    var l_soundsFactoryInterface int64 = p_soundsFactoryInterface
    _ = l_soundsFactoryInterface
        var l_logUtil int64 = LogUtil__s_getInstance_0()
        _ = l_logUtil
        if (jexc != 0) {
    return 0
    }
        var l_commonString int64 = CommonStrings__s_getInstance_0()
        _ = l_commonString
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSSS(l_logUtil, jgetf_START(l_commonString), AllBinaryMediaManager__sget_THIS(), jgetf_INIT(l_commonString))
        if (jexc != 0) {
    return 0
    }
        jm_addNormalPortion_2__hIS(ProgressCanvasFactory__s_getInstance_0(), 50, jr_literal(&jls_540d6356657f, "Media Manager"))
        if (jexc != 0) {
    return 0
    }
        jm_init_0(Sounds__new_1(l_soundsFactoryInterface))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryMediaManager__s_shutdown_1__pO(p_soundsFactoryInterface int64) int64 {
    AllBinaryMediaManager__clinit()
    var l_soundsFactoryInterface int64 = p_soundsFactoryInterface
    _ = l_soundsFactoryInterface
        jm_stopAll_0(Sounds__new_1(l_soundsFactoryInterface))
        if (jexc != 0) {
    return 0
    }
        jm_closeAll_0(Sounds__new_1(l_soundsFactoryInterface))
        if (jexc != 0) {
    return 0
    }
        jm_gc_0(TsUtil__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryMediaManager__s_createPlayer_1__pS(p_resource int64) int64 {
    AllBinaryMediaManager__clinit()
    var l_resource int64 = p_resource
    _ = l_resource
        if jt(jb(jt(jb(jt(jb(l_resource != 0)) && jt(jb(Manager__sget_TONE_DEVICE_LOCATOR() != 0)))) && jt(jm_startsWith_1__hS(l_resource, Manager__sget_TONE_DEVICE_LOCATOR())))) {
            return AllBinaryMediaManager__s_createPlayerFromInputStream_2__hOS__xByteArrayInputStream_String(ByteArrayInputStream__new_1(jgetf_NULL_BYTE_ARRAY(NullUtil__s_getInstance_0())), jm_getName_0(jgetf_MIME_AUDIO_TONE(AudioContentTypeDataFactory__s_getInstance_0())))
        } else if jt(jm_isFeature_1__hU(Features__s_getInstance_0(), jgetf_SOUND(GameFeatureFactory__s_getInstance_0()))) {
            for {
                var l_inputStream int64 = jm_getResourceAsStream_1__hS(ResourceUtil__s_getInstance_0(), l_resource)
                _ = l_inputStream
                if (jexc != 0) {
    break
    }
                var l_bufferedInputStream int64 = BufferedInputStream__new_1(l_inputStream)
                _ = l_bufferedInputStream
                if (jexc != 0) {
    break
    }
                return PCClipWavPlayer__new_1(l_bufferedInputStream)
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                var l_logUtil int64 = LogUtil__s_getInstance_0()
                _ = l_logUtil
                if (jexc != 0) {
    return 0
    }
                var l_commonString int64 = CommonStrings__s_getInstance_0()
                _ = l_commonString
                if (jexc != 0) {
    return 0
    }
                jm_put_4__hSSSU(l_logUtil, jgetf_EXCEPTION(l_commonString), AllBinaryMediaManager__sget_THIS(), AllBinaryMediaManager__uget_CREATE_PLAYER(0), l_e)
                if (jexc != 0) {
    return 0
    }
                return NoPlayer__sget_NO_PLAYER()
            }
            if (jexc != 0) {
    return 0
    }
        } else {
            return NoPlayer__sget_NO_PLAYER()
        }
    return 0
    return 0
}
func AllBinaryMediaManager__s_createPlayerFromInputStream_2__pOS(p_stream int64, p_type int64) int64 {
    AllBinaryMediaManager__clinit()
    var l_stream int64 = p_stream
    _ = l_stream
    var l_type int64 = p_type
    _ = l_type
        jthrow(MediaException__new_1(jr_literal(&jls_1e80efbdc6fb, "No Impl")))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryMediaManager__s_playTone_3__pIII(p_frequency int64, p_time int64, p_volume int64) int64 {
    AllBinaryMediaManager__clinit()
    var l_frequency int64 = p_frequency
    _ = l_frequency
    var l_time int64 = p_time
    _ = l_time
    var l_volume int64 = p_volume
    _ = l_volume
        jthrow(MediaException__new_1(jr_literal(&jls_1e80efbdc6fb, "No Impl")))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryMediaManager__s_isInitialized_0() int64 {
    AllBinaryMediaManager__clinit()
        return 1
    return 0
    return 0
}
var jls_01e39a645ae0 int64 = 0
var jls_ac36055dffb0 int64 = 0
var jls_540d6356657f int64 = 0
var jls_1e80efbdc6fb int64 = 0

