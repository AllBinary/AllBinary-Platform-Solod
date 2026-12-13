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
// jpackage org.allbinary.game.configuration

// jclass InGameFeatures extends Init
var InGameFeatures__sinit int64 = 0
func InGameFeatures__clinit() int64 {
    if (InGameFeatures__sinit != 0) {
        return 0
    }
    InGameFeatures__sinit = 1
    Init__clinit()
    return 0
    return 0
}
func InGameFeatures__initFields(this int64) int64 {
    return 0
    return 0
}
func InGameFeatures__init_0(this int64) int64 {
    Init__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return InGameFeatures__initFields(this)
    return 0
}
func InGameFeatures__new_0() int64 {
    InGameFeatures__clinit()
    var this int64 = jnew(jcid_InGameFeatures, jsize_InGameFeatures)
    _ = this
    InGameFeatures__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func InGameFeatures__m_init_0(this int64) int64 {
        var l_LABEL int64 = jr_literal(&jls_947f69ff1abb, "Screen Buttons")
        _ = l_LABEL
        var l_orientationData int64 = OrientationData__s_getInstance_0()
        _ = l_orientationData
        if (jexc != 0) {
    return 0
    }
        var l_exclusiveOrientationSensorVector int64 = jm_get_1__hO__xAny(jm_get_0(GameFeatureChoiceGroups__s_getExclusiveInstance_0()), jgetf_ORIENTATION_SENSOR_INPUT(l_orientationData))
        _ = l_exclusiveOrientationSensorVector
        if (jexc != 0) {
    return 0
    }
        var l_inGameFeatureChoiceGroups int64 = InGameFeatureChoiceGroups__s_getExclusiveInstance_0()
        _ = l_inGameFeatureChoiceGroups
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_exclusiveOrientationSensorVector != 0)) {
            var l_inGameExclusiveOrientationSensorVectorCanBeNull int64 = jm_get_1__hO__xAny(jm_get_0(l_inGameFeatureChoiceGroups), jgetf_ORIENTATION_SENSOR_INPUT(l_orientationData))
            _ = l_inGameExclusiveOrientationSensorVectorCanBeNull
            if (jexc != 0) {
    return 0
    }
            if jt(jb(l_inGameExclusiveOrientationSensorVectorCanBeNull == 0)) {
                jm_addToInGameMenu_0(this)
                if (jexc != 0) {
    return 0
    }
            } else {
                var l_inGameExclusiveOrientationSensorVector int64 = l_inGameExclusiveOrientationSensorVectorCanBeNull
                _ = l_inGameExclusiveOrientationSensorVector
                if jt(jb(jm_size_0(l_inGameExclusiveOrientationSensorVector) == 0)) {
                    jm_addToInGameMenu_0(this)
                    if (jexc != 0) {
    return 0
    }
                }
            }
        }
        var l_features int64 = Features__s_getInstance_0()
        _ = l_features
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(jt(jm_isFeature_1__hU(l_features, jgetf_SHOW_SCREEN_BUTTONS(TouchFeatureFactory__s_getInstance_0()))) || jt(jm_isFeature_1__hU(l_features, jgetf_AUTO_HIDE_SHOW_SCREEN_BUTTONS(TouchFeatureFactory__s_getInstance_0()))))) || jt(jm_isFeature_1__hU(l_features, jgetf_HIDE_SCREEN_BUTTONS(TouchFeatureFactory__s_getInstance_0()))))) {
            var l_exclusiveScreenButtonsVector int64 = BasicArrayListD__new_0()
            _ = l_exclusiveScreenButtonsVector
            if (jexc != 0) {
    return 0
    }
            var l_touchFeatureFactory int64 = TouchFeatureFactory__s_getInstance_0()
            _ = l_touchFeatureFactory
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hU(l_exclusiveScreenButtonsVector, jgetf_AUTO_HIDE_SHOW_SCREEN_BUTTONS(l_touchFeatureFactory))
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hU(l_exclusiveScreenButtonsVector, jgetf_SHOW_SCREEN_BUTTONS(l_touchFeatureFactory))
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hU(l_exclusiveScreenButtonsVector, jgetf_HIDE_SCREEN_BUTTONS(l_touchFeatureFactory))
            if (jexc != 0) {
    return 0
    }
            jm_add_2__hSO__xString_BasicArrayList(l_inGameFeatureChoiceGroups, l_LABEL, l_exclusiveScreenButtonsVector)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func InGameFeatures__m_addToInGameMenu_0(this int64) int64 {
        var l_orientationData int64 = OrientationData__s_getInstance_0()
        _ = l_orientationData
        if (jexc != 0) {
    return 0
    }
        var l_inGameExclusiveOrientationSensorVector int64 = BasicArrayListD__new_0()
        _ = l_inGameExclusiveOrientationSensorVector
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hU(l_inGameExclusiveOrientationSensorVector, jgetf_ORIENTATION_SENSORS(SensorFeatureFactory__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hU(l_inGameExclusiveOrientationSensorVector, jgetf_NO_ORIENTATION(SensorFeatureFactory__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_add_2__hSO__xString_BasicArrayList(InGameFeatureChoiceGroups__s_getExclusiveInstance_0(), jgetf_ORIENTATION_SENSOR_INPUT(l_orientationData), l_inGameExclusiveOrientationSensorVector)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func InGameFeatures__m_isAny_0(this int64) int64 {
        var l_features int64 = Features__s_getInstance_0()
        _ = l_features
        if (jexc != 0) {
    return 0
    }
        var l_touchFeatureFactory int64 = TouchFeatureFactory__s_getInstance_0()
        _ = l_touchFeatureFactory
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(jt(jm_isFeature_1__hU(l_features, jgetf_SHOW_SCREEN_BUTTONS(l_touchFeatureFactory))) || jt(jm_isFeature_1__hU(l_features, jgetf_AUTO_HIDE_SHOW_SCREEN_BUTTONS(l_touchFeatureFactory))))) || jt(jm_isFeature_1__hU(l_features, jgetf_HIDE_SCREEN_BUTTONS(l_touchFeatureFactory))))) {
            return 1
        }
        var l_exclusiveOrientationSensorVector int64 = jm_get_1__hO__xAny(jm_get_0(GameFeatureChoiceGroups__s_getExclusiveInstance_0()), jgetf_ORIENTATION_SENSOR_INPUT(OrientationData__s_getInstance_0()))
        _ = l_exclusiveOrientationSensorVector
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_exclusiveOrientationSensorVector != 0)) {
            return 1
        }
        return 0
    return 0
    return 0
}
var jls_947f69ff1abb int64 = 0

