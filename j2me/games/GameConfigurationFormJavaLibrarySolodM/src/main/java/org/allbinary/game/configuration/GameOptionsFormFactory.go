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
// jpackage org.allbinary.game.configuration

// jclass GameOptionsFormFactory extends Object
// jfield GameOptionsFormFactory logUtil
var GameOptionsFormFactory__sinit int64 = 0
var GameOptionsFormFactory__sv_instance int64 = 0
func GameOptionsFormFactory__sget_instance() int64 {
    GameOptionsFormFactory__clinit()
    return GameOptionsFormFactory__sv_instance
    return 0
}
func GameOptionsFormFactory__sset_instance(v int64) int64 {
    GameOptionsFormFactory__clinit()
    GameOptionsFormFactory__sv_instance = v
    return v
    return 0
}
func GameOptionsFormFactory__clinit() int64 {
    if (GameOptionsFormFactory__sinit != 0) {
        return 0
    }
    GameOptionsFormFactory__sinit = 1
    Object__clinit()
    GameOptionsFormFactory__sv_instance = GameOptionsFormFactory__new_0()
    return 0
    return 0
}
func GameOptionsFormFactory__initFields(this int64) int64 {
    GameOptionsFormFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameOptionsFormFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GameOptionsFormFactory__initFields(this)
    return 0
    return 0
}
func GameOptionsFormFactory__new_0() int64 {
    GameOptionsFormFactory__clinit()
    var this int64 = jnew(jcid_GameOptionsFormFactory, jsize_GameOptionsFormFactory)
    _ = this
    GameOptionsFormFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameOptionsFormFactory__s_getInstance_0() int64 {
    GameOptionsFormFactory__clinit()
        return GameOptionsFormFactory__sget_instance()
    return 0
    return 0
}
func GameOptionsFormFactory__m_init_4__pOSOO(this int64, p_commandListener int64, p_title int64, p_backgrounBasicColor int64, p_foregroundBasicColor int64) int64 {
    var l_commandListener int64 = p_commandListener
    _ = l_commandListener
    var l_title int64 = p_title
    _ = l_title
    var l_backgrounBasicColor int64 = p_backgrounBasicColor
    _ = l_backgrounBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        for {
            return GameOptionsForm__new_4(l_commandListener, l_title, l_backgrounBasicColor, l_foregroundBasicColor)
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
            jm_put_4__hSOSU(GameOptionsFormFactory__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_INIT(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
            return CommandForm__s_getNullCommandForm_0()
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

