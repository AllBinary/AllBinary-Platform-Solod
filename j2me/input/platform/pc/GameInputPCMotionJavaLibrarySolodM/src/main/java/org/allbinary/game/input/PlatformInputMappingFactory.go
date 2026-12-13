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
// jpackage org.allbinary.game.input

// jclass PlatformInputMappingFactory extends Object
// jfield PlatformInputMappingFactory logUtil inputToGameKeyMapping
var PlatformInputMappingFactory__sinit int64 = 0
var PlatformInputMappingFactory__sv_instance int64 = 0
func PlatformInputMappingFactory__sget_instance() int64 {
    PlatformInputMappingFactory__clinit()
    return PlatformInputMappingFactory__sv_instance
    return 0
}
func PlatformInputMappingFactory__sset_instance(v int64) int64 {
    PlatformInputMappingFactory__clinit()
    PlatformInputMappingFactory__sv_instance = v
    return v
    return 0
}
func PlatformInputMappingFactory__clinit() int64 {
    if (PlatformInputMappingFactory__sinit != 0) {
        return 0
    }
    PlatformInputMappingFactory__sinit = 1
    Object__clinit()
    PlatformInputMappingFactory__sv_instance = PlatformInputMappingFactory__new_0()
    return 0
    return 0
}
func PlatformInputMappingFactory__initFields(this int64) int64 {
    PlatformInputMappingFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    PlatformInputMappingFactory__uset_inputToGameKeyMapping(this, PersistentInputMapping__s_getNullInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PlatformInputMappingFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PlatformInputMappingFactory__initFields(this)
    return 0
}
func PlatformInputMappingFactory__new_0() int64 {
    PlatformInputMappingFactory__clinit()
    var this int64 = jnew(jcid_PlatformInputMappingFactory, jsize_PlatformInputMappingFactory)
    _ = this
    PlatformInputMappingFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PlatformInputMappingFactory__s_getInstance_0() int64 {
    PlatformInputMappingFactory__clinit()
        return PlatformInputMappingFactory__sget_instance()
    return 0
    return 0
}
func PlatformInputMappingFactory__m_getPersistentInputMappingInstance_0(this int64) int64 {
        for {
            if jt(jb(PlatformInputMappingFactory__uget_inputToGameKeyMapping(this) == PersistentInputMapping__s_getNullInstance_0())) {
                PlatformInputMappingFactory__uset_inputToGameKeyMapping(this, MotionLaptopGameInputMapping__new_0())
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
            jm_put_4__hSOSU(PlatformInputMappingFactory__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_GET_INSTANCE(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
        return PlatformInputMappingFactory__uget_inputToGameKeyMapping(this)
    return 0
    return 0
}

