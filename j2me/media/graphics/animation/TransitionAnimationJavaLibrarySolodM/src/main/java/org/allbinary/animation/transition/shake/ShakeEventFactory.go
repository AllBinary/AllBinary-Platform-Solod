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
// jpackage org.allbinary.animation.transition.shake

// jclass ShakeEventFactory extends Object
// jfield ShakeEventFactory MICRO SMALL MEDIUM LARGE
var ShakeEventFactory__sinit int64 = 0
var ShakeEventFactory__sv_instance int64 = 0
func ShakeEventFactory__sget_instance() int64 {
    ShakeEventFactory__clinit()
    return ShakeEventFactory__sv_instance
    return 0
}
func ShakeEventFactory__sset_instance(v int64) int64 {
    ShakeEventFactory__clinit()
    ShakeEventFactory__sv_instance = v
    return v
    return 0
}
func ShakeEventFactory__clinit() int64 {
    if (ShakeEventFactory__sinit != 0) {
        return 0
    }
    ShakeEventFactory__sinit = 1
    Object__clinit()
    ShakeEventFactory__sv_instance = ShakeEventFactory__new_0()
    return 0
    return 0
}
func ShakeEventFactory__initFields(this int64) int64 {
    ShakeEventFactory__uset_MICRO(this, ShakeEvent__new_0())
    if (jexc != 0) {
        return 0
    }
    ShakeEventFactory__uset_SMALL(this, ShakeEvent__new_0())
    if (jexc != 0) {
        return 0
    }
    ShakeEventFactory__uset_MEDIUM(this, ShakeEvent__new_0())
    if (jexc != 0) {
        return 0
    }
    ShakeEventFactory__uset_LARGE(this, ShakeEvent__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ShakeEventFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ShakeEventFactory__initFields(this)
    return 0
}
func ShakeEventFactory__new_0() int64 {
    ShakeEventFactory__clinit()
    var this int64 = jnew(jcid_ShakeEventFactory, jsize_ShakeEventFactory)
    _ = this
    ShakeEventFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ShakeEventFactory__s_getInstance_0() int64 {
    ShakeEventFactory__clinit()
        return ShakeEventFactory__sget_instance()
    return 0
    return 0
}
func ShakeEventFactory__m_init_0(this int64) int64 {
    return 0
    return 0
}

