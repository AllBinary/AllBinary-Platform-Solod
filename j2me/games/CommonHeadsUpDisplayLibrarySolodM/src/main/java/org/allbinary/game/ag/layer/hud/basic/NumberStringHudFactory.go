// 
// AllBinary Open License Version 1 
// Copyright (c) 2025 AllBinary 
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
// jpackage org.allbinary.game.ag.layer.hud.basic

// jclass NumberStringHudFactory extends Object
// jfield NumberStringHudFactory NULL_NUMBER_STRING_HUD
var NumberStringHudFactory__sinit int64 = 0
var NumberStringHudFactory__sv_instance int64 = 0
func NumberStringHudFactory__sget_instance() int64 {
    NumberStringHudFactory__clinit()
    return NumberStringHudFactory__sv_instance
    return 0
}
func NumberStringHudFactory__sset_instance(v int64) int64 {
    NumberStringHudFactory__clinit()
    NumberStringHudFactory__sv_instance = v
    return v
    return 0
}
func NumberStringHudFactory__clinit() int64 {
    if (NumberStringHudFactory__sinit != 0) {
        return 0
    }
    NumberStringHudFactory__sinit = 1
    Object__clinit()
    NumberStringHudFactory__sv_instance = NullUtil__s_getInstance_0()
    return 0
    return 0
}
func NumberStringHudFactory__initFields(this int64) int64 {
    NumberStringHudFactory__uset_NULL_NUMBER_STRING_HUD(this, jm_createHud_0(this))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func NumberStringHudFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NumberStringHudFactory__initFields(this)
    return 0
}
func NumberStringHudFactory__new_0() int64 {
    NumberStringHudFactory__clinit()
    var this int64 = jnew(jcid_NumberStringHudFactory, jsize_NumberStringHudFactory)
    _ = this
    NumberStringHudFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NumberStringHudFactory__s_getInstance_0() int64 {
    NumberStringHudFactory__clinit()
        if jt(jb(NumberStringHudFactory__sget_instance() == NullUtil__s_getInstance_0())) {
            NumberStringHudFactory__sset_instance(NumberStringHudFactory__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return NumberStringHudFactory__sget_instance()
    return 0
    return 0
}
func NumberStringHudFactory__m_createHud_0(this int64) int64 {
        for {
            return NumberStringHud__new_6(jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), 9, jgetf_ABSOLUTE(BasicHudFactory__s_getInstance_0()), 1, 0, jgetf_NULL_COLOR(BasicColorFactory__s_getInstance_0()))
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
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), this, jgetf_CONSTRUCTOR(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
            jthrow(RuntimeException__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

