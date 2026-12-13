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
// jpackage org.allbinary.input.gyro

// jclass OrientationData extends Object
// jfield OrientationData ORIENTATION_SENSOR_INPUT ORIENTATION_TYPE
var OrientationData__sinit int64 = 0
var OrientationData__sv_SINGLETON int64 = 0
func OrientationData__sget_SINGLETON() int64 {
    OrientationData__clinit()
    return OrientationData__sv_SINGLETON
    return 0
}
func OrientationData__sset_SINGLETON(v int64) int64 {
    OrientationData__clinit()
    OrientationData__sv_SINGLETON = v
    return v
    return 0
}
func OrientationData__clinit() int64 {
    if (OrientationData__sinit != 0) {
        return 0
    }
    OrientationData__sinit = 1
    Object__clinit()
    OrientationData__sv_SINGLETON = OrientationData__new_0()
    return 0
    return 0
}
func OrientationData__initFields(this int64) int64 {
    OrientationData__uset_ORIENTATION_SENSOR_INPUT(this, jr_literal(&jls_b1fec9af3343, "Orientation Sensor Input"))
    if (jexc != 0) {
        return 0
    }
    OrientationData__uset_ORIENTATION_TYPE(this, jr_literal(&jls_df9bd3ba29cb, "Orientation Type"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func OrientationData__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    OrientationData__initFields(this)
    return 0
    return 0
}
func OrientationData__new_0() int64 {
    OrientationData__clinit()
    var this int64 = jnew(jcid_OrientationData, jsize_OrientationData)
    _ = this
    OrientationData__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OrientationData__s_getInstance_0() int64 {
    OrientationData__clinit()
        return OrientationData__sget_SINGLETON()
    return 0
    return 0
}
var jls_b1fec9af3343 int64 = 0
var jls_df9bd3ba29cb int64 = 0

