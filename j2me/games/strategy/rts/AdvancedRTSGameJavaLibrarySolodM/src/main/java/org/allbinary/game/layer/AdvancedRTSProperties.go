// 
// AllBinary Open License Version 1 
// Copyright (c) 2025 AllBinary 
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
// jpackage org.allbinary.game.layer

// jclass AdvancedRTSProperties extends Object
// jfield AdvancedRTSProperties shakeListener vibration duration waypointBehaviorBase
var AdvancedRTSProperties__sinit int64 = 0
func AdvancedRTSProperties__clinit() int64 {
    if (AdvancedRTSProperties__sinit != 0) {
        return 0
    }
    AdvancedRTSProperties__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func AdvancedRTSProperties__initFields(this int64) int64 {
    return 0
    return 0
}
func AdvancedRTSProperties__s_createPropertiesSimulated_0() int64 {
    AdvancedRTSProperties__clinit()
        return AdvancedRTSProperties__new_4(NoShakeAnimationListener__sget_NO_SHAKE_ANIMATION_LISTENER(), AllBinaryNoVibration__sget_NO_VIBRATION(), 0, WaypointBehaviorBase__new_0())
    return 0
    return 0
}
func AdvancedRTSProperties__s_createProperties_0() int64 {
    AdvancedRTSProperties__clinit()
        return AdvancedRTSProperties__new_4(ShakeAnimationListenerFactory__s_getInstance_0(), AllBinaryVibration__s_getInstance_0(), ji(jm_intValue_0(jm_getValue_0(jgetf_VIBRATION(GameConfigurationCentral__s_getInstance_0()))) * 100), WaypointBehaviorBase__new_0())
    return 0
    return 0
}
func AdvancedRTSProperties__init_4(this int64, p_shakeListener int64, p_vibration int64, p_duration int64, p_waypointBehaviorBase int64) int64 {
    var l_shakeListener int64 = p_shakeListener
    _ = l_shakeListener
    var l_vibration int64 = p_vibration
    _ = l_vibration
    var l_duration int64 = p_duration
    _ = l_duration
    var l_waypointBehaviorBase int64 = p_waypointBehaviorBase
    _ = l_waypointBehaviorBase
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AdvancedRTSProperties__initFields(this)
        AdvancedRTSProperties__uset_shakeListener(this, l_shakeListener)
        AdvancedRTSProperties__uset_vibration(this, l_vibration)
        AdvancedRTSProperties__uset_duration(this, l_duration)
        AdvancedRTSProperties__uset_waypointBehaviorBase(this, l_waypointBehaviorBase)
    return 0
    return 0
}
func AdvancedRTSProperties__new_4(p_shakeListener int64, p_vibration int64, p_duration int64, p_waypointBehaviorBase int64) int64 {
    AdvancedRTSProperties__clinit()
    var this int64 = jnew(jcid_AdvancedRTSProperties, jsize_AdvancedRTSProperties)
    _ = this
    AdvancedRTSProperties__init_4(this, p_shakeListener, p_vibration, p_duration, p_waypointBehaviorBase)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

