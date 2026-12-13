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

// jclass InputFeatureFactory extends Object
// jfield InputFeatureFactory REMOVE_DUPLICATE_KEY_PRESSES INPUT_MAPPING MULTI_KEY_PRESS SINGLE_KEY_REPEAT_PRESS SINGLE_KEY_PRESS
var InputFeatureFactory__sinit int64 = 0
var InputFeatureFactory__sv_instance int64 = 0
func InputFeatureFactory__sget_instance() int64 {
    InputFeatureFactory__clinit()
    return InputFeatureFactory__sv_instance
    return 0
}
func InputFeatureFactory__sset_instance(v int64) int64 {
    InputFeatureFactory__clinit()
    InputFeatureFactory__sv_instance = v
    return v
    return 0
}
func InputFeatureFactory__clinit() int64 {
    if (InputFeatureFactory__sinit != 0) {
        return 0
    }
    InputFeatureFactory__sinit = 1
    Object__clinit()
    InputFeatureFactory__sv_instance = InputFeatureFactory__new_0()
    return 0
    return 0
}
func InputFeatureFactory__initFields(this int64) int64 {
    InputFeatureFactory__uset_REMOVE_DUPLICATE_KEY_PRESSES(this, InputFeature__new_1(jr_literal(&jls_e453ba8fd850, "Remove Duplicate Key Presses")))
    if (jexc != 0) {
        return 0
    }
    InputFeatureFactory__uset_INPUT_MAPPING(this, InputFeature__new_1(jr_literal(&jls_d3750dea5d9d, "Input Mapping")))
    if (jexc != 0) {
        return 0
    }
    InputFeatureFactory__uset_MULTI_KEY_PRESS(this, InputFeature__new_1(jr_literal(&jls_47766d4565a9, "Multi Key Press")))
    if (jexc != 0) {
        return 0
    }
    InputFeatureFactory__uset_SINGLE_KEY_REPEAT_PRESS(this, InputFeature__new_1(jr_literal(&jls_cfabaade892b, "Single Key Repeat Press")))
    if (jexc != 0) {
        return 0
    }
    InputFeatureFactory__uset_SINGLE_KEY_PRESS(this, InputFeature__new_1(jr_literal(&jls_aaca1f60123c, "Single Key Press")))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func InputFeatureFactory__s_getInstance_0() int64 {
    InputFeatureFactory__clinit()
        return InputFeatureFactory__sget_instance()
    return 0
    return 0
}
func InputFeatureFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    InputFeatureFactory__initFields(this)
    return 0
    return 0
}
func InputFeatureFactory__new_0() int64 {
    InputFeatureFactory__clinit()
    var this int64 = jnew(jcid_InputFeatureFactory, jsize_InputFeatureFactory)
    _ = this
    InputFeatureFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func InputFeatureFactory__m_isSingleKeyProcessing_0(this int64) int64 {
        var l_features int64 = Features__s_getInstance_0()
        _ = l_features
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jm_isFeature_1__hO(l_features, InputFeatureFactory__uget_SINGLE_KEY_REPEAT_PRESS(this))) || jt(jm_isFeature_1__hO(l_features, InputFeatureFactory__uget_SINGLE_KEY_PRESS(this))))) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}
var jls_e453ba8fd850 int64 = 0
var jls_d3750dea5d9d int64 = 0
var jls_47766d4565a9 int64 = 0
var jls_cfabaade892b int64 = 0
var jls_aaca1f60123c int64 = 0

