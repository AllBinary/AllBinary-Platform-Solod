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
func AllBinaryMediaManager__clinit() int64 {
    if (AllBinaryMediaManager__sinit != 0) {
        return 0
    }
    AllBinaryMediaManager__sinit = 1
    Object__clinit()
    AllBinaryMediaManager__sv_THIS = jr_literal(&jls_779e1e543029, "AllBinaryMediaManagerNoMediaMIDP1")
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
func AllBinaryMediaManager__s_createPlayerFromInputStream_2__pOS(p_stream int64, p_type int64) int64 {
    AllBinaryMediaManager__clinit()
    var l_stream int64 = p_stream
    _ = l_stream
    var l_type int64 = p_type
    _ = l_type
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
        jm_putF_3__hSSS(l_logUtil, jgetf_START(l_commonString), AllBinaryMediaManager__sget_THIS(), jr_literal(&jls_b8719dd13fac, "creatPlayer(InputStream)"))
        if (jexc != 0) {
    return 0
    }
        return NoPlayer__sget_NO_PLAYER()
    return 0
    return 0
}
func AllBinaryMediaManager__s_createPlayer_1__pS(p_locator int64) int64 {
    AllBinaryMediaManager__clinit()
    var l_locator int64 = p_locator
    _ = l_locator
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
        jm_putF_3__hSSS(l_logUtil, jgetf_START(l_commonString), AllBinaryMediaManager__sget_THIS(), jr_literal(&jls_982e6cc8143e, "creatPlayer(locator)"))
        if (jexc != 0) {
    return 0
    }
        return NoPlayer__sget_NO_PLAYER()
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
    return 0
    return 0
}
func AllBinaryMediaManager__s_getSupportedContentTypes_1__pS(p_protocol int64) int64 {
    AllBinaryMediaManager__clinit()
    var l_protocol int64 = p_protocol
    _ = l_protocol
        return jm_getArrayInstance_0(StringUtil__s_getInstance_0())
    return 0
    return 0
}
func AllBinaryMediaManager__s_getSupportedProtocols_1__pS(p_content_type int64) int64 {
    AllBinaryMediaManager__clinit()
    var l_content_type int64 = p_content_type
    _ = l_content_type
        return jm_getArrayInstance_0(StringUtil__s_getInstance_0())
    return 0
    return 0
}
var jls_779e1e543029 int64 = 0
var jls_540d6356657f int64 = 0
var jls_b8719dd13fac int64 = 0
var jls_982e6cc8143e int64 = 0

