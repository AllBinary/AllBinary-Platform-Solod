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

// jclass OrientationToGameKeyEvent extends Object
// jfield OrientationToGameKeyEvent allBinaryGyroSensor MIN
var OrientationToGameKeyEvent__sinit int64 = 0
func OrientationToGameKeyEvent__clinit() int64 {
    if (OrientationToGameKeyEvent__sinit != 0) {
        return 0
    }
    OrientationToGameKeyEvent__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func OrientationToGameKeyEvent__initFields(this int64) int64 {
    OrientationToGameKeyEvent__uset_MIN(this, 15)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func OrientationToGameKeyEvent__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    OrientationToGameKeyEvent__initFields(this)
        if jt(jm_isFeature_1__hU(Features__s_getInstance_0(), jgetf_NO_ORIENTATION(SensorFeatureFactory__s_getInstance_0()))) {
            OrientationToGameKeyEvent__uset_allBinaryGyroSensor(this, NoGyroSensor__new_0())
            if (jexc != 0) {
    return 0
    }
        } else {
            jthrow(Exception__new_1(jr_literal(&jls_13937ca1a09d, "Not Such Feature")))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func OrientationToGameKeyEvent__new_0() int64 {
    OrientationToGameKeyEvent__clinit()
    var this int64 = jnew(jcid_OrientationToGameKeyEvent, jsize_OrientationToGameKeyEvent)
    _ = this
    OrientationToGameKeyEvent__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OrientationToGameKeyEvent__m_setAllBinaryGyroSensor_1__pO(this int64, p_allBinaryGyroSensor int64) int64 {
    var l_allBinaryGyroSensor int64 = p_allBinaryGyroSensor
    _ = l_allBinaryGyroSensor
        OrientationToGameKeyEvent__uset_allBinaryGyroSensor(this, l_allBinaryGyroSensor)
    return 0
    return 0
}
func OrientationToGameKeyEvent__m_getAllBinaryGyroSensor_0(this int64) int64 {
        return OrientationToGameKeyEvent__uget_allBinaryGyroSensor(this)
    return 0
    return 0
}
func OrientationToGameKeyEvent__m_process_0(this int64) int64 {
    return 0
    return 0
}
func OrientationToGameKeyEvent__m_updateGameKeyEvents_4__pOIII(this int64, p_orientation int64, p_yaw int64, p_pitch int64, p_roll int64) int64 {
    var l_orientation int64 = p_orientation
    _ = l_orientation
    var l_yaw int64 = p_yaw
    _ = l_yaw
    var l_pitch int64 = p_pitch
    _ = l_pitch
    var l_roll int64 = p_roll
    _ = l_roll
    return 0
    return 0
}
var jls_13937ca1a09d int64 = 0

