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
// jpackage org.allbinary.input.accelerometer

// jclass AccelerometerSensorFactory extends Object
var AccelerometerSensorFactory__sinit int64 = 0
var AccelerometerSensorFactory__sv_allBinaryAccelerometerSensor int64 = 0
func AccelerometerSensorFactory__sget_allBinaryAccelerometerSensor() int64 {
    AccelerometerSensorFactory__clinit()
    return AccelerometerSensorFactory__sv_allBinaryAccelerometerSensor
    return 0
}
func AccelerometerSensorFactory__sset_allBinaryAccelerometerSensor(v int64) int64 {
    AccelerometerSensorFactory__clinit()
    AccelerometerSensorFactory__sv_allBinaryAccelerometerSensor = v
    return v
    return 0
}
func AccelerometerSensorFactory__clinit() int64 {
    if (AccelerometerSensorFactory__sinit != 0) {
        return 0
    }
    AccelerometerSensorFactory__sinit = 1
    Object__clinit()
    AccelerometerSensorFactory__sv_allBinaryAccelerometerSensor = AllBinaryOrientationSensor__sget_NULL_ALLBINARY_ORIENTATION_SENSOR()
    return 0
    return 0
}
func AccelerometerSensorFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func AccelerometerSensorFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AccelerometerSensorFactory__initFields(this)
    return 0
}
func AccelerometerSensorFactory__new_0() int64 {
    AccelerometerSensorFactory__clinit()
    var this int64 = jnew(jcid_AccelerometerSensorFactory, jsize_AccelerometerSensorFactory)
    _ = this
    AccelerometerSensorFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AccelerometerSensorFactory__s_init_0() int64 {
    AccelerometerSensorFactory__clinit()
        var l_features int64 = Features__s_getInstance_0()
        _ = l_features
        if (jexc != 0) {
    return 0
    }
        var l_sensorFeatureFactory int64 = SensorFeatureFactory__s_getInstance_0()
        _ = l_sensorFeatureFactory
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isFeature_1__hU(l_features, jgetf_ORIENTATION_SENSORS(l_sensorFeatureFactory))) {
            jthrow(Exception__new_1(jr_literal(&jls_c0336da602bb, "No Orientation Sensors")))
            if (jexc != 0) {
    return 0
    }
        } else if jt(jm_isFeature_1__hU(l_features, jgetf_SIMULATED_ORIENTATION_SENSORS(l_sensorFeatureFactory))) {
            jthrow(Exception__new_1(jr_literal(&jls_fc4f41a219af, "No Simulation Sensors")))
            if (jexc != 0) {
    return 0
    }
        } else if jt(jm_isFeature_1__hU(l_features, jgetf_NO_ORIENTATION(l_sensorFeatureFactory))) {
            AccelerometerSensorFactory__sset_allBinaryAccelerometerSensor(NoAccelerometerSensor__new_0())
            if (jexc != 0) {
    return 0
    }
        } else {
            jthrow(Exception__new_1(jr_literal(&jls_f766fb9f3187, "Not Such SensorFeature")))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func AccelerometerSensorFactory__s_getInstance_0() int64 {
    AccelerometerSensorFactory__clinit()
        return AccelerometerSensorFactory__sget_allBinaryAccelerometerSensor()
    return 0
    return 0
}
var jls_c0336da602bb int64 = 0
var jls_fc4f41a219af int64 = 0
var jls_f766fb9f3187 int64 = 0

