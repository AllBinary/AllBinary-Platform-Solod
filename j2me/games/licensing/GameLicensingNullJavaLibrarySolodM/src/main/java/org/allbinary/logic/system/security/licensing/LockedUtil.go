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
// jpackage org.allbinary.logic.system.security.licensing

// jclass LockedUtil extends Object implements LockedUtilInterface
var LockedUtil__sinit int64 = 0
var LockedUtil__sv_instance int64 = 0
func LockedUtil__sget_instance() int64 {
    LockedUtil__clinit()
    return LockedUtil__sv_instance
    return 0
}
func LockedUtil__sset_instance(v int64) int64 {
    LockedUtil__clinit()
    LockedUtil__sv_instance = v
    return v
    return 0
}
func LockedUtil__clinit() int64 {
    if (LockedUtil__sinit != 0) {
        return 0
    }
    LockedUtil__sinit = 1
    Object__clinit()
    LockedUtil__sv_instance = LockedUtil__new_0()
    return 0
    return 0
}
func LockedUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func LockedUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return LockedUtil__initFields(this)
    return 0
}
func LockedUtil__new_0() int64 {
    LockedUtil__clinit()
    var this int64 = jnew(jcid_LockedUtil, jsize_LockedUtil)
    _ = this
    LockedUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LockedUtil__s_getInstance_0() int64 {
    LockedUtil__clinit()
        return LockedUtil__sget_instance()
    return 0
    return 0
}
func LockedUtil__m_isLocked_0(this int64) int64 {
        return 1
    return 0
    return 0
}
func LockedUtil__m_isLockedFeature_1__pO(this int64, p_lockableFeatrue int64) int64 {
    var l_lockableFeatrue int64 = p_lockableFeatrue
    _ = l_lockableFeatrue
        return 1
    return 0
    return 0
}

