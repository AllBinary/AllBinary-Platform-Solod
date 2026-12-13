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

// jclass AllBinaryOrientationSensor extends AllBinarySensor
// jfield AllBinaryOrientationSensor sensorDataFloatArray listener
var AllBinaryOrientationSensor__sinit int64 = 0
var AllBinaryOrientationSensor__sv_NULL_ALLBINARY_ORIENTATION_SENSOR int64 = 0
func AllBinaryOrientationSensor__sget_NULL_ALLBINARY_ORIENTATION_SENSOR() int64 {
    AllBinaryOrientationSensor__clinit()
    return AllBinaryOrientationSensor__sv_NULL_ALLBINARY_ORIENTATION_SENSOR
    return 0
}
func AllBinaryOrientationSensor__sset_NULL_ALLBINARY_ORIENTATION_SENSOR(v int64) int64 {
    AllBinaryOrientationSensor__clinit()
    AllBinaryOrientationSensor__sv_NULL_ALLBINARY_ORIENTATION_SENSOR = v
    return v
    return 0
}
func AllBinaryOrientationSensor__clinit() int64 {
    if (AllBinaryOrientationSensor__sinit != 0) {
        return 0
    }
    AllBinaryOrientationSensor__sinit = 1
    AllBinarySensor__clinit()
    AllBinaryOrientationSensor__sv_NULL_ALLBINARY_ORIENTATION_SENSOR = AllBinaryOrientationSensor__new_0()
    return 0
    return 0
}
func AllBinaryOrientationSensor__initFields(this int64) int64 {
    AllBinaryOrientationSensor__uset_sensorDataFloatArray(this, PrimitiveFloatUtil__s_getArrayInstance_0())
    if (jexc != 0) {
        return 0
    }
    AllBinaryOrientationSensor__uset_listener(this, NoCompleteMotionGestureInputEventListener__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AllBinaryOrientationSensor__m_setCompleteMotionGestureInputEventListener_1__pO(this int64, p_completeMotionGestureInputEventListenerInterface int64) int64 {
    var l_completeMotionGestureInputEventListenerInterface int64 = p_completeMotionGestureInputEventListenerInterface
    _ = l_completeMotionGestureInputEventListenerInterface
        AllBinaryOrientationSensor__uset_listener(this, l_completeMotionGestureInputEventListenerInterface)
    return 0
    return 0
}
func AllBinaryOrientationSensor__init_0(this int64) int64 {
    AllBinarySensor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AllBinaryOrientationSensor__initFields(this)
    return 0
    return 0
}
func AllBinaryOrientationSensor__new_0() int64 {
    AllBinaryOrientationSensor__clinit()
    var this int64 = jnew(jcid_AllBinaryOrientationSensor, jsize_AllBinaryOrientationSensor)
    _ = this
    AllBinaryOrientationSensor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AllBinaryOrientationSensor__m_getOrientation_0(this int64) int64 {
        jthrow(Exception__new_1(jgetf_NOT_IMPLEMENTED(AllBinaryOrientationSensor__uget_commonStrings(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

