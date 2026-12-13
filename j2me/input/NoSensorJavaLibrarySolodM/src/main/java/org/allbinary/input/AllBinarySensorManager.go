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
// jpackage org.allbinary.input

// jclass AllBinarySensorManager extends Object
// jfield AllBinarySensorManager logUtil commonStrings ORIENTATION_SENSOR_INPUT ORIENTATION_TYPE list
var AllBinarySensorManager__sinit int64 = 0
var AllBinarySensorManager__sv_instance int64 = 0
func AllBinarySensorManager__sget_instance() int64 {
    AllBinarySensorManager__clinit()
    return AllBinarySensorManager__sv_instance
    return 0
}
func AllBinarySensorManager__sset_instance(v int64) int64 {
    AllBinarySensorManager__clinit()
    AllBinarySensorManager__sv_instance = v
    return v
    return 0
}
func AllBinarySensorManager__clinit() int64 {
    if (AllBinarySensorManager__sinit != 0) {
        return 0
    }
    AllBinarySensorManager__sinit = 1
    Object__clinit()
    AllBinarySensorManager__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func AllBinarySensorManager__initFields(this int64) int64 {
    AllBinarySensorManager__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    AllBinarySensorManager__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    AllBinarySensorManager__uset_ORIENTATION_SENSOR_INPUT(this, jr_literal(&jls_b1fec9af3343, "Orientation Sensor Input"))
    if (jexc != 0) {
        return 0
    }
    AllBinarySensorManager__uset_ORIENTATION_TYPE(this, jr_literal(&jls_df9bd3ba29cb, "Orientation Type"))
    if (jexc != 0) {
        return 0
    }
    AllBinarySensorManager__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AllBinarySensorManager__s_getInstance_0() int64 {
    AllBinarySensorManager__clinit()
        if jt(jb(AllBinarySensorManager__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            AllBinarySensorManager__sset_instance(AllBinarySensorManager__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return AllBinarySensorManager__sget_instance()
    return 0
    return 0
}
func AllBinarySensorManager__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AllBinarySensorManager__initFields(this)
        for {
            GyroSensorFactory__s_init_0()
            if (jexc != 0) {
    break
    }
            AccelerometerSensorFactory__s_init_0()
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(AllBinarySensorManager__uget_logUtil(this), jgetf_EXCEPTION(AllBinarySensorManager__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(AllBinarySensorManager__uget_commonStrings(this)), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinarySensorManager__new_0() int64 {
    AllBinarySensorManager__clinit()
    var this int64 = jnew(jcid_AllBinarySensorManager, jsize_AllBinarySensorManager)
    _ = this
    AllBinarySensorManager__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AllBinarySensorManager__m_init_0(this int64) int64 {
    return 0
    return 0
}
func AllBinarySensorManager__m_getSensorNamesList_0(this int64) int64 {
        return AllBinarySensorManager__uget_list(this)
    return 0
    return 0
}
func AllBinarySensorManager__m_shutdown_0(this int64) int64 {
    return 0
    return 0
}
var jls_b1fec9af3343 int64 = 0
var jls_df9bd3ba29cb int64 = 0

