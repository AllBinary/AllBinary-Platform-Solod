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
// jpackage org.allbinary.view

// jclass CenterStaticViewPositionFactory extends Object
var CenterStaticViewPositionFactory__sinit int64 = 0
func CenterStaticViewPositionFactory__clinit() int64 {
    if (CenterStaticViewPositionFactory__sinit != 0) {
        return 0
    }
    CenterStaticViewPositionFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func CenterStaticViewPositionFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func CenterStaticViewPositionFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CenterStaticViewPositionFactory__initFields(this)
    return 0
    return 0
}
func CenterStaticViewPositionFactory__new_0() int64 {
    CenterStaticViewPositionFactory__clinit()
    var this int64 = jnew(jcid_CenterStaticViewPositionFactory, jsize_CenterStaticViewPositionFactory)
    _ = this
    CenterStaticViewPositionFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CenterStaticViewPositionFactory__m_getInstance_1__pI(this int64, p_z int64) int64 {
    var l_z int64 = p_z
    _ = l_z
        var l_displayInfoSingleton int64 = DisplayInfoSingleton__s_getInstance_0()
        _ = l_displayInfoSingleton
        if (jexc != 0) {
    return 0
    }
        return StaticViewPosition__new_3((jishr(jm_getLastWidth_0(l_displayInfoSingleton), 1)), (jishr(jm_getLastHeight_0(l_displayInfoSingleton), 1)), l_z)
    return 0
    return 0
}

