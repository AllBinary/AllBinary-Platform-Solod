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
// jpackage org.allbinary.graphics.paint

// jclass StatePaintableFactory extends Object
var StatePaintableFactory__sinit int64 = 0
var StatePaintableFactory__sv_instance int64 = 0
func StatePaintableFactory__sget_instance() int64 {
    StatePaintableFactory__clinit()
    return StatePaintableFactory__sv_instance
    return 0
}
func StatePaintableFactory__sset_instance(v int64) int64 {
    StatePaintableFactory__clinit()
    StatePaintableFactory__sv_instance = v
    return v
    return 0
}
func StatePaintableFactory__clinit() int64 {
    if (StatePaintableFactory__sinit != 0) {
        return 0
    }
    StatePaintableFactory__sinit = 1
    Object__clinit()
    StatePaintableFactory__sv_instance = StatePaintable__new_0()
    return 0
    return 0
}
func StatePaintableFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func StatePaintableFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return StatePaintableFactory__initFields(this)
    return 0
}
func StatePaintableFactory__new_0() int64 {
    StatePaintableFactory__clinit()
    var this int64 = jnew(jcid_StatePaintableFactory, jsize_StatePaintableFactory)
    _ = this
    StatePaintableFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func StatePaintableFactory__s_getInstance_0() int64 {
    StatePaintableFactory__clinit()
        return StatePaintableFactory__sget_instance()
    return 0
    return 0
}

