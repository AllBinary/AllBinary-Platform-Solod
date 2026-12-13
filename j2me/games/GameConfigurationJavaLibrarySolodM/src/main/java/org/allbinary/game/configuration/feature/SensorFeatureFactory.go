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
// jpackage org.allbinary.game.configuration.feature

// jclass SensorFeatureFactory extends Object
// jfield SensorFeatureFactory NO_ORIENTATION ORIENTATION_SENSORS SIMULATED_ORIENTATION_SENSORS YAW YAW_MINUS_RIGHT_PLUS_LEFT YAW_MINUS_LEFT_PLUS_RIGHT PITCH ROLL
var SensorFeatureFactory__sinit int64 = 0
var SensorFeatureFactory__sv_instance int64 = 0
func SensorFeatureFactory__sget_instance() int64 {
    SensorFeatureFactory__clinit()
    return SensorFeatureFactory__sv_instance
    return 0
}
func SensorFeatureFactory__sset_instance(v int64) int64 {
    SensorFeatureFactory__clinit()
    SensorFeatureFactory__sv_instance = v
    return v
    return 0
}
func SensorFeatureFactory__clinit() int64 {
    if (SensorFeatureFactory__sinit != 0) {
        return 0
    }
    SensorFeatureFactory__sinit = 1
    Object__clinit()
    SensorFeatureFactory__sv_instance = SensorFeatureFactory__new_0()
    return 0
    return 0
}
func SensorFeatureFactory__initFields(this int64) int64 {
    SensorFeatureFactory__uset_NO_ORIENTATION(this, SensorFeature__new_1(jr_literal(&jls_3f9afa38fd70, "No Orientation")))
    if (jexc != 0) {
        return 0
    }
    SensorFeatureFactory__uset_ORIENTATION_SENSORS(this, SensorFeature__new_1(jr_literal(&jls_c657d1c7dae8, "Orientation Sensors")))
    if (jexc != 0) {
        return 0
    }
    SensorFeatureFactory__uset_SIMULATED_ORIENTATION_SENSORS(this, SensorFeature__new_1(jr_literal(&jls_8cf2cb9769f9, "Simulated Orientation Sensors")))
    if (jexc != 0) {
        return 0
    }
    SensorFeatureFactory__uset_YAW(this, SensorFeature__new_1(jr_literal(&jls_03bc98c9dbec, "Yaw")))
    if (jexc != 0) {
        return 0
    }
    SensorFeatureFactory__uset_YAW_MINUS_RIGHT_PLUS_LEFT(this, SensorFeature__new_1(jr_literal(&jls_b38eb5cd0cd6, "Yaw -Right +Left")))
    if (jexc != 0) {
        return 0
    }
    SensorFeatureFactory__uset_YAW_MINUS_LEFT_PLUS_RIGHT(this, SensorFeature__new_1(jr_literal(&jls_8cee0ade2ce5, "Yaw -Left +Right ")))
    if (jexc != 0) {
        return 0
    }
    SensorFeatureFactory__uset_PITCH(this, SensorFeature__new_1(jr_literal(&jls_178d1657c41a, "Pitch")))
    if (jexc != 0) {
        return 0
    }
    SensorFeatureFactory__uset_ROLL(this, SensorFeature__new_1(jr_literal(&jls_0405a6dc32dd, "Roll")))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func SensorFeatureFactory__s_getInstance_0() int64 {
    SensorFeatureFactory__clinit()
        return SensorFeatureFactory__sget_instance()
    return 0
    return 0
}
func SensorFeatureFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    SensorFeatureFactory__initFields(this)
    return 0
    return 0
}
func SensorFeatureFactory__new_0() int64 {
    SensorFeatureFactory__clinit()
    var this int64 = jnew(jcid_SensorFeatureFactory, jsize_SensorFeatureFactory)
    _ = this
    SensorFeatureFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_3f9afa38fd70 int64 = 0
var jls_c657d1c7dae8 int64 = 0
var jls_8cf2cb9769f9 int64 = 0
var jls_03bc98c9dbec int64 = 0
var jls_b38eb5cd0cd6 int64 = 0
var jls_8cee0ade2ce5 int64 = 0
var jls_178d1657c41a int64 = 0
var jls_0405a6dc32dd int64 = 0

