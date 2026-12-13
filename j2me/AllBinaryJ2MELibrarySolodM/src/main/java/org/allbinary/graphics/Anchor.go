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
// jpackage org.allbinary.graphics

// jclass Anchor extends Object
var Anchor__sinit int64 = 0
var Anchor__sv_TOP_LEFT int64 = 0
func Anchor__sget_TOP_LEFT() int64 {
    Anchor__clinit()
    return Anchor__sv_TOP_LEFT
    return 0
}
func Anchor__sset_TOP_LEFT(v int64) int64 {
    Anchor__clinit()
    Anchor__sv_TOP_LEFT = v
    return v
    return 0
}
func Anchor__clinit() int64 {
    if (Anchor__sinit != 0) {
        return 0
    }
    Anchor__sinit = 1
    Object__clinit()
    Anchor__sv_TOP_LEFT = (Graphics__sget_TOP() & Graphics__sget_LEFT())
    return 0
    return 0
}
func Anchor__initFields(this int64) int64 {
    return 0
    return 0
}
func Anchor__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return Anchor__initFields(this)
    return 0
}
func Anchor__new_0() int64 {
    Anchor__clinit()
    var this int64 = jnew(jcid_Anchor, jsize_Anchor)
    _ = this
    Anchor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

