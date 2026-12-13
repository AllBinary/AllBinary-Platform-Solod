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

// jclass PickedUpLayerInterfaceFactory extends PickedUpLayerInterfaceFactoryBase
// jfield PickedUpLayerInterfaceFactory pickedUpLayerType iconLayer animationInterface
var PickedUpLayerInterfaceFactory__sinit int64 = 0
func PickedUpLayerInterfaceFactory__clinit() int64 {
    if (PickedUpLayerInterfaceFactory__sinit != 0) {
        return 0
    }
    PickedUpLayerInterfaceFactory__sinit = 1
    PickedUpLayerInterfaceFactoryBase__clinit()
    return 0
    return 0
}
func PickedUpLayerInterfaceFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func PickedUpLayerInterfaceFactory__init_3(this int64, p_pickeUpLayerType int64, p_iconLayer int64, p_animationInterface int64) int64 {
    var l_pickeUpLayerType int64 = p_pickeUpLayerType
    _ = l_pickeUpLayerType
    var l_iconLayer int64 = p_iconLayer
    _ = l_iconLayer
    var l_animationInterface int64 = p_animationInterface
    _ = l_animationInterface
    PickedUpLayerInterfaceFactoryBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PickedUpLayerInterfaceFactory__initFields(this)
        PickedUpLayerInterfaceFactory__uset_pickedUpLayerType(this, l_pickeUpLayerType)
        PickedUpLayerInterfaceFactory__uset_animationInterface(this, l_animationInterface)
        PickedUpLayerInterfaceFactory__uset_iconLayer(this, l_iconLayer)
    return 0
    return 0
}
func PickedUpLayerInterfaceFactory__new_3(p_pickeUpLayerType int64, p_iconLayer int64, p_animationInterface int64) int64 {
    PickedUpLayerInterfaceFactory__clinit()
    var this int64 = jnew(jcid_PickedUpLayerInterfaceFactory, jsize_PickedUpLayerInterfaceFactory)
    _ = this
    PickedUpLayerInterfaceFactory__init_3(this, p_pickeUpLayerType, p_iconLayer, p_animationInterface)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PickedUpLayerInterfaceFactory__m_getIconLayer_0(this int64) int64 {
        return PickedUpLayerInterfaceFactory__uget_iconLayer(this)
    return 0
    return 0
}
func PickedUpLayerInterfaceFactory__m_getAnimationInterface_0(this int64) int64 {
        return PickedUpLayerInterfaceFactory__uget_animationInterface(this)
    return 0
    return 0
}
func PickedUpLayerInterfaceFactory__m_getPickedUpLayerType_0(this int64) int64 {
        return PickedUpLayerInterfaceFactory__uget_pickedUpLayerType(this)
    return 0
    return 0
}

