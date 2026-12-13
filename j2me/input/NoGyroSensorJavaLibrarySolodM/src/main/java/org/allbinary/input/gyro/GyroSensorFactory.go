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

// jclass GyroSensorFactory extends Object
var GyroSensorFactory__sinit int64 = 0
var GyroSensorFactory__sv_allBinaryGyroSensor int64 = 0
func GyroSensorFactory__sget_allBinaryGyroSensor() int64 {
    GyroSensorFactory__clinit()
    return GyroSensorFactory__sv_allBinaryGyroSensor
    return 0
}
func GyroSensorFactory__sset_allBinaryGyroSensor(v int64) int64 {
    GyroSensorFactory__clinit()
    GyroSensorFactory__sv_allBinaryGyroSensor = v
    return v
    return 0
}
func GyroSensorFactory__clinit() int64 {
    if (GyroSensorFactory__sinit != 0) {
        return 0
    }
    GyroSensorFactory__sinit = 1
    Object__clinit()
    GyroSensorFactory__sv_allBinaryGyroSensor = AllBinaryOrientationSensor__sget_NULL_ALLBINARY_ORIENTATION_SENSOR()
    return 0
    return 0
}
func GyroSensorFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func GyroSensorFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GyroSensorFactory__initFields(this)
    return 0
}
func GyroSensorFactory__new_0() int64 {
    GyroSensorFactory__clinit()
    var this int64 = jnew(jcid_GyroSensorFactory, jsize_GyroSensorFactory)
    _ = this
    GyroSensorFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GyroSensorFactory__s_init_0() int64 {
    GyroSensorFactory__clinit()
        GyroSensorFactory__sset_allBinaryGyroSensor(NoGyroSensor__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GyroSensorFactory__s_getInstance_0() int64 {
    GyroSensorFactory__clinit()
        return GyroSensorFactory__sget_allBinaryGyroSensor()
    return 0
    return 0
}

