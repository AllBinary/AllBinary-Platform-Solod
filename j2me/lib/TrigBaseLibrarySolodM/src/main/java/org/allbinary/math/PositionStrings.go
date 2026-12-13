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
// jpackage org.allbinary.math

// jclass PositionStrings extends Object
// jfield PositionStrings X Y X_LABEL Y_LABEL Z_LABEL DX_LABEL DY_LABEL DZ_LABEL
var PositionStrings__sinit int64 = 0
var PositionStrings__sv_instance int64 = 0
func PositionStrings__sget_instance() int64 {
    PositionStrings__clinit()
    return PositionStrings__sv_instance
    return 0
}
func PositionStrings__sset_instance(v int64) int64 {
    PositionStrings__clinit()
    PositionStrings__sv_instance = v
    return v
    return 0
}
func PositionStrings__clinit() int64 {
    if (PositionStrings__sinit != 0) {
        return 0
    }
    PositionStrings__sinit = 1
    Object__clinit()
    PositionStrings__sv_instance = PositionStrings__new_0()
    return 0
    return 0
}
func PositionStrings__initFields(this int64) int64 {
    PositionStrings__uset_X(this, jr_literal(&jls_3fbf839fa0e7, "x"))
    if (jexc != 0) {
        return 0
    }
    PositionStrings__uset_Y(this, jr_literal(&jls_989a9adf9cfc, "y"))
    if (jexc != 0) {
        return 0
    }
    PositionStrings__uset_X_LABEL(this, jr_literal(&jls_9cc9b1bf82ff, "x: "))
    if (jexc != 0) {
        return 0
    }
    PositionStrings__uset_Y_LABEL(this, jr_literal(&jls_c147f40a2355, "y: "))
    if (jexc != 0) {
        return 0
    }
    PositionStrings__uset_Z_LABEL(this, jr_literal(&jls_1f801c6995b6, "z: "))
    if (jexc != 0) {
        return 0
    }
    PositionStrings__uset_DX_LABEL(this, jr_literal(&jls_506865635d5a, "dx: "))
    if (jexc != 0) {
        return 0
    }
    PositionStrings__uset_DY_LABEL(this, jr_literal(&jls_77adc16c7884, "dy: "))
    if (jexc != 0) {
        return 0
    }
    PositionStrings__uset_DZ_LABEL(this, jr_literal(&jls_240eca81f54d, "dz: "))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PositionStrings__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PositionStrings__initFields(this)
    return 0
}
func PositionStrings__new_0() int64 {
    PositionStrings__clinit()
    var this int64 = jnew(jcid_PositionStrings, jsize_PositionStrings)
    _ = this
    PositionStrings__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PositionStrings__s_getInstance_0() int64 {
    PositionStrings__clinit()
        return PositionStrings__sget_instance()
    return 0
    return 0
}
var jls_3fbf839fa0e7 int64 = 0
var jls_989a9adf9cfc int64 = 0
var jls_9cc9b1bf82ff int64 = 0
var jls_c147f40a2355 int64 = 0
var jls_1f801c6995b6 int64 = 0
var jls_506865635d5a int64 = 0
var jls_77adc16c7884 int64 = 0
var jls_240eca81f54d int64 = 0

