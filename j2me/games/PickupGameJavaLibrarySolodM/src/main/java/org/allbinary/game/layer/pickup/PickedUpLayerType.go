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
// jpackage org.allbinary.game.layer.pickup

// jclass PickedUpLayerType extends Object
// jfield PickedUpLayerType name
var PickedUpLayerType__sinit int64 = 0
func PickedUpLayerType__clinit() int64 {
    if (PickedUpLayerType__sinit != 0) {
        return 0
    }
    PickedUpLayerType__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func PickedUpLayerType__initFields(this int64) int64 {
    return 0
    return 0
}
func PickedUpLayerType__init_1(this int64, p_name int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PickedUpLayerType__initFields(this)
        PickedUpLayerType__uset_name(this, l_name)
    return 0
    return 0
}
func PickedUpLayerType__new_1(p_name int64) int64 {
    PickedUpLayerType__clinit()
    var this int64 = jnew(jcid_PickedUpLayerType, jsize_PickedUpLayerType)
    _ = this
    PickedUpLayerType__init_1(this, p_name)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PickedUpLayerType__m_toString_0(this int64) int64 {
        return PickedUpLayerType__uget_name(this)
    return 0
    return 0
}

