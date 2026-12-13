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

// jclass InGameOptionsFormFactory extends Object
// jfield InGameOptionsFormFactory logUtil SINGLETON
var InGameOptionsFormFactory__sinit int64 = 0
var InGameOptionsFormFactory__sv_instance int64 = 0
func InGameOptionsFormFactory__sget_instance() int64 {
    InGameOptionsFormFactory__clinit()
    return InGameOptionsFormFactory__sv_instance
    return 0
}
func InGameOptionsFormFactory__sset_instance(v int64) int64 {
    InGameOptionsFormFactory__clinit()
    InGameOptionsFormFactory__sv_instance = v
    return v
    return 0
}
func InGameOptionsFormFactory__clinit() int64 {
    if (InGameOptionsFormFactory__sinit != 0) {
        return 0
    }
    InGameOptionsFormFactory__sinit = 1
    Object__clinit()
    InGameOptionsFormFactory__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func InGameOptionsFormFactory__initFields(this int64) int64 {
    InGameOptionsFormFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    InGameOptionsFormFactory__uset_SINGLETON(this, CommandForm__s_getNullCommandForm_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func InGameOptionsFormFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return InGameOptionsFormFactory__initFields(this)
    return 0
}
func InGameOptionsFormFactory__new_0() int64 {
    InGameOptionsFormFactory__clinit()
    var this int64 = jnew(jcid_InGameOptionsFormFactory, jsize_InGameOptionsFormFactory)
    _ = this
    InGameOptionsFormFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func InGameOptionsFormFactory__s_getInstance_0() int64 {
    InGameOptionsFormFactory__clinit()
        if jt(jb(InGameOptionsFormFactory__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            InGameOptionsFormFactory__sset_instance(InGameOptionsFormFactory__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return InGameOptionsFormFactory__sget_instance()
    return 0
    return 0
}
func InGameOptionsFormFactory__m_init_5__pOOSOO(this int64, p_commandListener int64, p_initInterface int64, p_title int64, p_backgrounBasicColor int64, p_foregroundBasicColor int64) int64 {
    var l_commandListener int64 = p_commandListener
    _ = l_commandListener
    var l_initInterface int64 = p_initInterface
    _ = l_initInterface
    var l_title int64 = p_title
    _ = l_title
    var l_backgrounBasicColor int64 = p_backgrounBasicColor
    _ = l_backgrounBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        for {
            if jt(jb(InGameOptionsFormFactory__uget_SINGLETON(this) == CommandForm__s_getNullCommandForm_0())) {
                jm_init_0(l_initInterface)
                if (jexc != 0) {
    break
    }
                InGameOptionsFormFactory__uset_SINGLETON(this, InGameOptionsForm__new_4(l_commandListener, l_title, l_backgrounBasicColor, l_foregroundBasicColor))
                if (jexc != 0) {
    break
    }
            }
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
            jm_put_4__hSOSU(InGameOptionsFormFactory__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_INIT(l_commonStrings), l_e)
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
func InGameOptionsFormFactory__m_get_0(this int64) int64 {
        return InGameOptionsFormFactory__uget_SINGLETON(this)
    return 0
    return 0
}

