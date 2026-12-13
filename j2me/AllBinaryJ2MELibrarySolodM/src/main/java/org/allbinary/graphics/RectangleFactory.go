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

// jclass RectangleFactory extends Object
var RectangleFactory__sinit int64 = 0
var RectangleFactory__sv_SINGLETON int64 = 0
func RectangleFactory__sget_SINGLETON() int64 {
    RectangleFactory__clinit()
    return RectangleFactory__sv_SINGLETON
    return 0
}
func RectangleFactory__sset_SINGLETON(v int64) int64 {
    RectangleFactory__clinit()
    RectangleFactory__sv_SINGLETON = v
    return v
    return 0
}
var RectangleFactory__sv_ARRAY_OF_ARRAYS int64 = 0
func RectangleFactory__sget_ARRAY_OF_ARRAYS() int64 {
    RectangleFactory__clinit()
    return RectangleFactory__sv_ARRAY_OF_ARRAYS
    return 0
}
func RectangleFactory__sset_ARRAY_OF_ARRAYS(v int64) int64 {
    RectangleFactory__clinit()
    RectangleFactory__sv_ARRAY_OF_ARRAYS = v
    return v
    return 0
}
func RectangleFactory__clinit() int64 {
    if (RectangleFactory__sinit != 0) {
        return 0
    }
    RectangleFactory__sinit = 1
    Object__clinit()
    RectangleFactory__sv_SINGLETON = Rectangle__new_3(jgetf_ZERO_ZERO(PointFactory__s_getInstance_0()), 0, 0)
    RectangleFactory__sv_ARRAY_OF_ARRAYS = jr_newArray2(0, 0)
    return 0
    return 0
}
func RectangleFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func RectangleFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return RectangleFactory__initFields(this)
    return 0
}
func RectangleFactory__new_0() int64 {
    RectangleFactory__clinit()
    var this int64 = jnew(jcid_RectangleFactory, jsize_RectangleFactory)
    _ = this
    RectangleFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

