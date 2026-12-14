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
// jpackage org.allbinary.game.combat.destroy

// jclass DestroyableBaseBehavior extends Object implements DestroyableInterface
var DestroyableBaseBehavior__sinit int64 = 0
var DestroyableBaseBehavior__sv_instance int64 = 0
func DestroyableBaseBehavior__sget_instance() int64 {
    DestroyableBaseBehavior__clinit()
    return DestroyableBaseBehavior__sv_instance
    return 0
}
func DestroyableBaseBehavior__sset_instance(v int64) int64 {
    DestroyableBaseBehavior__clinit()
    DestroyableBaseBehavior__sv_instance = v
    return v
    return 0
}
func DestroyableBaseBehavior__clinit() int64 {
    if (DestroyableBaseBehavior__sinit != 0) {
        return 0
    }
    DestroyableBaseBehavior__sinit = 1
    Object__clinit()
    DestroyableBaseBehavior__sv_instance = DestroyableBaseBehavior__new_0()
    return 0
    return 0
}
func DestroyableBaseBehavior__initFields(this int64) int64 {
    return 0
    return 0
}
func DestroyableBaseBehavior__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return DestroyableBaseBehavior__initFields(this)
    return 0
}
func DestroyableBaseBehavior__new_0() int64 {
    DestroyableBaseBehavior__clinit()
    var this int64 = jnew(jcid_DestroyableBaseBehavior, jsize_DestroyableBaseBehavior)
    _ = this
    DestroyableBaseBehavior__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DestroyableBaseBehavior__s_getInstance_0() int64 {
    DestroyableBaseBehavior__clinit()
        return DestroyableBaseBehavior__sget_instance()
    return 0
    return 0
}
func DestroyableBaseBehavior__m_getName_0(this int64) int64 {
        return jm_getName_0(jr_classObject(jclass(this)))
    return 0
    return 0
}
func DestroyableBaseBehavior__m_isDestroyed_0(this int64) int64 {
        jthrow(Exception__new_1(jgetf_NOT_IMPLEMENTED(CommonStrings__s_getInstance_0())))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func DestroyableBaseBehavior__m_setDestroyed_1__pZ(this int64, p_destroyed int64) int64 {
    var l_destroyed int64 = p_destroyed
    _ = l_destroyed
    return 0
    return 0
}

