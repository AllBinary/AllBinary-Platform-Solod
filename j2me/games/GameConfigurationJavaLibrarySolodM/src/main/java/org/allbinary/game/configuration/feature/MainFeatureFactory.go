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

// jclass MainFeatureFactory extends Object
// jfield MainFeatureFactory FULL_SCREEN TITLE_BAR STATIC LOAD_ONDEMAND LOAD_ALL
var MainFeatureFactory__sinit int64 = 0
var MainFeatureFactory__sv_instance int64 = 0
func MainFeatureFactory__sget_instance() int64 {
    MainFeatureFactory__clinit()
    return MainFeatureFactory__sv_instance
    return 0
}
func MainFeatureFactory__sset_instance(v int64) int64 {
    MainFeatureFactory__clinit()
    MainFeatureFactory__sv_instance = v
    return v
    return 0
}
func MainFeatureFactory__clinit() int64 {
    if (MainFeatureFactory__sinit != 0) {
        return 0
    }
    MainFeatureFactory__sinit = 1
    Object__clinit()
    MainFeatureFactory__sv_instance = MainFeatureFactory__new_0()
    return 0
    return 0
}
func MainFeatureFactory__initFields(this int64) int64 {
    MainFeatureFactory__uset_FULL_SCREEN(this, Feature__new_1(jr_literal(&jls_1cb1c75f4a73, "Full Screen")))
    if (jexc != 0) {
        return 0
    }
    MainFeatureFactory__uset_TITLE_BAR(this, Feature__new_1(jr_literal(&jls_448a3570d9c7, "Title Bar")))
    if (jexc != 0) {
        return 0
    }
    MainFeatureFactory__uset_STATIC(this, Feature__new_1(jr_literal(&jls_bb285198df64, "Static Dependent Feature")))
    if (jexc != 0) {
        return 0
    }
    MainFeatureFactory__uset_LOAD_ONDEMAND(this, Feature__new_1(jr_literal(&jls_33c3718edaeb, "Load OnDemand")))
    if (jexc != 0) {
        return 0
    }
    MainFeatureFactory__uset_LOAD_ALL(this, Feature__new_1(jr_literal(&jls_be5230a58be5, "Load All")))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func MainFeatureFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return MainFeatureFactory__initFields(this)
    return 0
}
func MainFeatureFactory__new_0() int64 {
    MainFeatureFactory__clinit()
    var this int64 = jnew(jcid_MainFeatureFactory, jsize_MainFeatureFactory)
    _ = this
    MainFeatureFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MainFeatureFactory__s_getInstance_0() int64 {
    MainFeatureFactory__clinit()
        return MainFeatureFactory__sget_instance()
    return 0
    return 0
}
var jls_1cb1c75f4a73 int64 = 0
var jls_448a3570d9c7 int64 = 0
var jls_bb285198df64 int64 = 0
var jls_33c3718edaeb int64 = 0
var jls_be5230a58be5 int64 = 0

