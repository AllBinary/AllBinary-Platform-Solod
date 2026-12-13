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

// jclass PickupBehavior extends Object implements PickupBehaviorInterface
// jfield PickupBehavior logUtil countedIndex ownerLayerInterface
var PickupBehavior__sinit int64 = 0
var PickupBehavior__sv_NULL_PICKUP_BEHAVIOR int64 = 0
func PickupBehavior__sget_NULL_PICKUP_BEHAVIOR() int64 {
    PickupBehavior__clinit()
    return PickupBehavior__sv_NULL_PICKUP_BEHAVIOR
    return 0
}
func PickupBehavior__sset_NULL_PICKUP_BEHAVIOR(v int64) int64 {
    PickupBehavior__clinit()
    PickupBehavior__sv_NULL_PICKUP_BEHAVIOR = v
    return v
    return 0
}
func PickupBehavior__clinit() int64 {
    if (PickupBehavior__sinit != 0) {
        return 0
    }
    PickupBehavior__sinit = 1
    Object__clinit()
    PickupBehavior__sv_NULL_PICKUP_BEHAVIOR = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func PickupBehavior__initFields(this int64) int64 {
    PickupBehavior__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PickupBehavior__s_getNullInstance_0() int64 {
    PickupBehavior__clinit()
        if jt(jb(PickupBehavior__sget_NULL_PICKUP_BEHAVIOR() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            PickupBehavior__sset_NULL_PICKUP_BEHAVIOR(PickupBehavior__new_2(CollidableCompositeLayer__s_getNullInstance_0(), 0))
            if (jexc != 0) {
    return 0
    }
        }
        return PickupBehavior__sget_NULL_PICKUP_BEHAVIOR()
    return 0
    return 0
}
func PickupBehavior__init_2(this int64, p_ownerLayerInterface int64, p_countedIndex int64) int64 {
    var l_ownerLayerInterface int64 = p_ownerLayerInterface
    _ = l_ownerLayerInterface
    var l_countedIndex int64 = p_countedIndex
    _ = l_countedIndex
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PickupBehavior__initFields(this)
        PickupBehavior__uset_ownerLayerInterface(this, l_ownerLayerInterface)
        PickupBehavior__uset_countedIndex(this, l_countedIndex)
    return 0
    return 0
}
func PickupBehavior__new_2(p_ownerLayerInterface int64, p_countedIndex int64) int64 {
    PickupBehavior__clinit()
    var this int64 = jnew(jcid_PickupBehavior, jsize_PickupBehavior)
    _ = this
    PickupBehavior__init_2(this, p_ownerLayerInterface, p_countedIndex)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PickupBehavior__m_doPickup_1__pO(this int64, p_pickupProcessorInterface int64) int64 {
    var l_pickupProcessorInterface int64 = p_pickupProcessorInterface
    _ = l_pickupProcessorInterface
        for {
            var l_healthInterfaceCompositeInterface int64 = PickupBehavior__uget_ownerLayerInterface(this)
            _ = l_healthInterfaceCompositeInterface
            if jt(jm_isAlive_0(jm_getHealthInterface_0(l_healthInterfaceCompositeInterface))) {
                jm_process_1__hO(l_pickupProcessorInterface, PickupBehavior__uget_ownerLayerInterface(this))
                if (jexc != 0) {
    break
    }
            }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(PickupBehavior__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_9866e2e23b09, "doPickup"), l_e)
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
func PickupBehavior__m_doPickupLayer_1__pO(this int64, p_pickupLayerInterface int64) int64 {
    var l_pickupLayerInterface int64 = p_pickupLayerInterface
    _ = l_pickupLayerInterface
        for {
            var l_pickedUpLayerInterfaceFactoryInterface int64 = jm_getPickedUpLayerInterfaceFactoryInterface_0(l_pickupLayerInterface)
            _ = l_pickedUpLayerInterfaceFactoryInterface
            if (jexc != 0) {
    break
    }
            var l_pickedUpLayerType int64 = jm_getPickedUpLayerType_0(l_pickedUpLayerInterfaceFactoryInterface)
            _ = l_pickedUpLayerType
            if (jexc != 0) {
    break
    }
            var l_pickedUpLayerTypeFactory int64 = PickedUpLayerTypeFactory__s_getInstance_0()
            _ = l_pickedUpLayerTypeFactory
            if (jexc != 0) {
    break
    }
            if jt(jb(jt(jb(jt(jb(jt(jb(l_pickedUpLayerType == jgetf_BEAM(l_pickedUpLayerTypeFactory))) || jt(jb(l_pickedUpLayerType == jgetf_MINE(l_pickedUpLayerTypeFactory))))) || jt(jb(l_pickedUpLayerType == jgetf_PROJECTILE(l_pickedUpLayerTypeFactory))))) || jt(jb(l_pickedUpLayerType == jgetf_ENHANCEMENT(l_pickedUpLayerTypeFactory))))) {
                jm_add_1__hO__xCountedPickedUpLayerInterfaceFactoryInterface(this, l_pickedUpLayerInterfaceFactoryInterface)
                if (jexc != 0) {
    break
    }
            } else if jt(jb(jm_getPickedUpLayerType_0(l_pickedUpLayerInterfaceFactoryInterface) == jgetf_PART(l_pickedUpLayerTypeFactory))) {
                var l_collidableDestroyableDamageableLayer int64 = PickupBehavior__uget_ownerLayerInterface(this)
                _ = l_collidableDestroyableDamageableLayer
                jm_addPart_1__hO__xPickedUpLayerInterfaceFactoryInterface(l_collidableDestroyableDamageableLayer, l_pickedUpLayerInterfaceFactoryInterface)
                if (jexc != 0) {
    break
    }
            } else if jt(jb(l_pickedUpLayerType == jgetf_NONE(l_pickedUpLayerTypeFactory))) {
            } else {
                var l_pickupProcessorInterface int64 = l_pickedUpLayerInterfaceFactoryInterface
                _ = l_pickupProcessorInterface
                jm_doPickup_1__hO__xPickupProcessorInterface(this, l_pickupProcessorInterface)
                if (jexc != 0) {
    break
    }
            }
            jm_setPickedUp_0(l_pickupLayerInterface)
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            PreLogUtil__s_putOE_4__hSOSU(jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_9866e2e23b09, "doPickup"), l_e)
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
func PickupBehavior__m_add_1__pO(this int64, p_countedPickedUpLayerInterfaceFactoryInterface int64) int64 {
    var l_countedPickedUpLayerInterfaceFactoryInterface int64 = p_countedPickedUpLayerInterfaceFactoryInterface
    _ = l_countedPickedUpLayerInterfaceFactoryInterface
        var l_partIndex int64 = ji(jm_getId_0(l_countedPickedUpLayerInterfaceFactoryInterface) + PickupBehavior__uget_countedIndex(this))
        _ = l_partIndex
        if (jexc != 0) {
    return 0
    }
        jm_addAt_2__hOI__xCountedPickedUpLayerInterfaceFactoryInterface_int(this, l_countedPickedUpLayerInterfaceFactoryInterface, l_partIndex)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PickupBehavior__m_addAt_2__pOI(this int64, p_countedPickedUpLayerInterfaceFactoryInterface int64, p_partIndex int64) int64 {
    var l_countedPickedUpLayerInterfaceFactoryInterface int64 = p_countedPickedUpLayerInterfaceFactoryInterface
    _ = l_countedPickedUpLayerInterfaceFactoryInterface
    var l_partIndex int64 = p_partIndex
    _ = l_partIndex
        var l_collidableDestroyableDamageableLayer int64 = PickupBehavior__uget_ownerLayerInterface(this)
        _ = l_collidableDestroyableDamageableLayer
        var l_countedLayerInterfaceFactory int64 = jr_aget(jm_getPartInterfaceArray_0(l_collidableDestroyableDamageableLayer), l_partIndex)
        _ = l_countedLayerInterfaceFactory
        if (jexc != 0) {
    return 0
    }
        jm_setTotal_1__hI(l_countedLayerInterfaceFactory, ji(jm_getTotal_0(l_countedLayerInterfaceFactory) + jm_getTotal_0(l_countedPickedUpLayerInterfaceFactoryInterface)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PickupBehavior__m_getFirstAvailableCountedLayerInterfaceFactory_1__pA(this int64, p_pickedUpLayerTypeArray int64) int64 {
    var l_pickedUpLayerTypeArray int64 = p_pickedUpLayerTypeArray
    _ = l_pickedUpLayerTypeArray
        var l_collidableDestroyableDamageableLayer int64 = PickupBehavior__uget_ownerLayerInterface(this)
        _ = l_collidableDestroyableDamageableLayer
        var l_partInterfaceArray int64 = jm_getPartInterfaceArray_0(l_collidableDestroyableDamageableLayer)
        _ = l_partInterfaceArray
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_partInterfaceArray)
        _ = l_size
        var l_nextCountedLayerInterfaceFactory int64 = 0
        _ = l_nextCountedLayerInterfaceFactory
        var l_countedPickedUpLayerInterfaceFactory int64 = 0
        _ = l_countedPickedUpLayerInterfaceFactory
        {
            var l_index int64 = PickupBehavior__uget_countedIndex(this)
        _ = l_index
            var jfirst_N74677 bool = true
_ = jfirst_N74677
            for {
                if (!jfirst_N74677) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N74677 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_nextCountedLayerInterfaceFactory = jr_aget(jm_getPartInterfaceArray_0(l_collidableDestroyableDamageableLayer), l_index)
            if (jexc != 0) {
    break
    }
            l_countedPickedUpLayerInterfaceFactory = jm_getCountedPickedUpLayerInterfaceFactory_0(l_nextCountedLayerInterfaceFactory)
            if (jexc != 0) {
    break
    }
            {
                var l_index2 int64 = jr_alen(l_pickedUpLayerTypeArray)
            _ = l_index2
                var jfirst_N74775 bool = true
_ = jfirst_N74775
                for {
                    jfirst_N74775 = false
                    if (!jt(jb(jr_predec(&l_index2) >= 0))) {
                        break
                    }
                if jt(jb(jm_getPickedUpLayerType_0(l_countedPickedUpLayerInterfaceFactory) == jr_aget(l_pickedUpLayerTypeArray, l_index2))) {
                    if jt(jb(jm_getTotal_0(l_nextCountedLayerInterfaceFactory) > 0)) {
                        return l_nextCountedLayerInterfaceFactory
                    }
                }
                }
            }
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return CountedLayerInterfaceFactoryPart__sget_NULL_COUNTED_LAYER_INTERFACE_FACTORY()
    return 0
    return 0
}
func PickupBehavior__m_getCountedLayerInterfaceFactoryForSlot_1__pI(this int64, p_slotIndex int64) int64 {
    var l_slotIndex int64 = p_slotIndex
    _ = l_slotIndex
        var l_currentSlot int64 = 0
        _ = l_currentSlot
        var l_collidableDestroyableDamageableLayer int64 = PickupBehavior__uget_ownerLayerInterface(this)
        _ = l_collidableDestroyableDamageableLayer
        var l_partInterfaceArray int64 = jm_getPartInterfaceArray_0(l_collidableDestroyableDamageableLayer)
        _ = l_partInterfaceArray
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_partInterfaceArray)
        _ = l_size
        var l_nextCountedLayerInterfaceFactory int64 = 0
        _ = l_nextCountedLayerInterfaceFactory
        {
            var l_index int64 = PickupBehavior__uget_countedIndex(this)
        _ = l_index
            var jfirst_N75310 bool = true
_ = jfirst_N75310
            for {
                if (!jfirst_N75310) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N75310 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_nextCountedLayerInterfaceFactory = jr_aget(jm_getPartInterfaceArray_0(l_collidableDestroyableDamageableLayer), l_index)
            if (jexc != 0) {
    break
    }
            if jt(jb(jm_getTotal_0(l_nextCountedLayerInterfaceFactory) > 0)) {
                if jt(jb(l_currentSlot == l_slotIndex)) {
                    return l_nextCountedLayerInterfaceFactory
                } else {
                    l_currentSlot = ji(l_currentSlot + 1)
                }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return CountedLayerInterfaceFactoryPart__sget_NULL_COUNTED_LAYER_INTERFACE_FACTORY()
    return 0
    return 0
}
func PickupBehavior__m_getCountedIndex_0(this int64) int64 {
        return PickupBehavior__uget_countedIndex(this)
    return 0
    return 0
}
var jls_9866e2e23b09 int64 = 0

