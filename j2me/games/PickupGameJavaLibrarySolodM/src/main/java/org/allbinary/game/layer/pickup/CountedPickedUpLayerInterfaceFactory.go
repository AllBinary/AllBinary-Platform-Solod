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

// jclass CountedPickedUpLayerInterfaceFactory extends PickedUpLayerInterfaceFactory implements CountedPickedUpLayerInterfaceFactoryInterface
// jfield CountedPickedUpLayerInterfaceFactory id
var CountedPickedUpLayerInterfaceFactory__sinit int64 = 0
var CountedPickedUpLayerInterfaceFactory__sv_NULL_COUNTED_PICKUP_LAYER_FACTORY int64 = 0
func CountedPickedUpLayerInterfaceFactory__sget_NULL_COUNTED_PICKUP_LAYER_FACTORY() int64 {
    CountedPickedUpLayerInterfaceFactory__clinit()
    return CountedPickedUpLayerInterfaceFactory__sv_NULL_COUNTED_PICKUP_LAYER_FACTORY
    return 0
}
func CountedPickedUpLayerInterfaceFactory__sset_NULL_COUNTED_PICKUP_LAYER_FACTORY(v int64) int64 {
    CountedPickedUpLayerInterfaceFactory__clinit()
    CountedPickedUpLayerInterfaceFactory__sv_NULL_COUNTED_PICKUP_LAYER_FACTORY = v
    return v
    return 0
}
func CountedPickedUpLayerInterfaceFactory__clinit() int64 {
    if (CountedPickedUpLayerInterfaceFactory__sinit != 0) {
        return 0
    }
    CountedPickedUpLayerInterfaceFactory__sinit = 1
    PickedUpLayerInterfaceFactory__clinit()
    CountedPickedUpLayerInterfaceFactory__sv_NULL_COUNTED_PICKUP_LAYER_FACTORY = CountedPickedUpLayerInterfaceFactory__new_3(jgetf_NONE(PickedUpLayerTypeFactory__s_getInstance_0()), IconLayer__sget_NULL_ICON_LAYER(), jm_getInstance_1__hI(NullAnimationFactory__s_getFactoryInstance_0(), 0))
    return 0
    return 0
}
func CountedPickedUpLayerInterfaceFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func CountedPickedUpLayerInterfaceFactory__init_3(this int64, p_pickeUpLayerType int64, p_iconLayer int64, p_animationInterface int64) int64 {
    var l_pickeUpLayerType int64 = p_pickeUpLayerType
    _ = l_pickeUpLayerType
    var l_iconLayer int64 = p_iconLayer
    _ = l_iconLayer
    var l_animationInterface int64 = p_animationInterface
    _ = l_animationInterface
        PickedUpLayerInterfaceFactory__init_3(this, l_pickeUpLayerType, l_iconLayer, l_animationInterface)
        if (jexc != 0) {
    return 0
    }
        CountedPickedUpLayerInterfaceFactory__initFields(this)
        var l_list int64 = jm_getList_0(CountedPickedUpLayerInterfaceFactoryPool__s_getInstance_0())
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        CountedPickedUpLayerInterfaceFactory__uset_id(this, jm_size_0(l_list))
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO(l_list, this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CountedPickedUpLayerInterfaceFactory__new_3(p_pickeUpLayerType int64, p_iconLayer int64, p_animationInterface int64) int64 {
    CountedPickedUpLayerInterfaceFactory__clinit()
    var this int64 = jnew(jcid_CountedPickedUpLayerInterfaceFactory, jsize_CountedPickedUpLayerInterfaceFactory)
    _ = this
    CountedPickedUpLayerInterfaceFactory__init_3(this, p_pickeUpLayerType, p_iconLayer, p_animationInterface)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CountedPickedUpLayerInterfaceFactory__m_getNextInstance_4__pOIII(this int64, p_hashtable int64, p_x int64, p_y int64, p_z int64) int64 {
    var l_hashtable int64 = p_hashtable
    _ = l_hashtable
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_z int64 = p_z
    _ = l_z
        jthrow(Exception__new_1(jgetf_NOT_IMPLEMENTED(CommonStrings__s_getInstance_0())))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CountedPickedUpLayerInterfaceFactory__m_getTotal_0(this int64) int64 {
        return (-1)
    return 0
    return 0
}
func CountedPickedUpLayerInterfaceFactory__m_getId_0(this int64) int64 {
        return CountedPickedUpLayerInterfaceFactory__uget_id(this)
    return 0
    return 0
}

