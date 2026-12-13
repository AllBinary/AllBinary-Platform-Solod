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
// jpackage org.allbinary.game.ag.ai

// jclass MultiKeyPressesAI extends KeyPressesAI
// jfield MultiKeyPressesAI toggleTimeHelper gameTickTimeDelayHelper
var MultiKeyPressesAI__sinit int64 = 0
func MultiKeyPressesAI__clinit() int64 {
    if (MultiKeyPressesAI__sinit != 0) {
        return 0
    }
    MultiKeyPressesAI__sinit = 1
    KeyPressesAI__clinit()
    return 0
    return 0
}
func MultiKeyPressesAI__initFields(this int64) int64 {
    MultiKeyPressesAI__uset_toggleTimeHelper(this, TimeDelayHelper__new_1(600))
    if (jexc != 0) {
        return 0
    }
    MultiKeyPressesAI__uset_gameTickTimeDelayHelper(this, GameTickTimeDelayHelperFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func MultiKeyPressesAI__init_3(this int64, p_hashtable int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    var l_hashtable int64 = p_hashtable
    _ = l_hashtable
    var l_ownerLayerInterface int64 = p_ownerLayerInterface
    _ = l_ownerLayerInterface
    var l_gameInput int64 = p_gameInput
    _ = l_gameInput
        KeyPressesAI__init_3(this, l_hashtable, l_ownerLayerInterface, l_gameInput)
        if (jexc != 0) {
    return 0
    }
        MultiKeyPressesAI__initFields(this)
        jm_update_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MultiKeyPressesAI__new_3(p_hashtable int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    MultiKeyPressesAI__clinit()
    var this int64 = jnew(jcid_MultiKeyPressesAI, jsize_MultiKeyPressesAI)
    _ = this
    MultiKeyPressesAI__init_3(this, p_hashtable, p_ownerLayerInterface, p_gameInput)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MultiKeyPressesAI__m_processAI_1__pO(this int64, p_allBinaryLayerManager int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
    return 0
    return 0
}
func MultiKeyPressesAI__m_update_0(this int64) int64 {
        var l_gameInput int64 = jm_getGameInput_0(this)
        _ = l_gameInput
        if (jexc != 0) {
    return 0
    }
        var l_keys int64 = MultiKeyPressesAI__uget_keys(this)
        _ = l_keys
        var l_size int64 = jr_alen(l_keys)
        _ = l_size
        if jt(jm_isOn_0(this)) {
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N71785 bool = true
_ = jfirst_N71785
                for {
                    if (!jfirst_N71785) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N71785 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                var l_key int64 = jm_intValue_0(jr_aget(l_keys, l_index))
                _ = l_key
                if (jexc != 0) {
    break
    }
                if jt(jb(l_key != (-1))) {
                    jm_add_1__hU(l_gameInput, jm_getInstanceForKey_2__hOI(MultiKeyPressesAI__uget_gameKeyEventFactory(this), this, l_key))
                    if (jexc != 0) {
    break
    }
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
        } else {
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N71564 bool = true
_ = jfirst_N71564
                for {
                    if (!jfirst_N71564) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N71564 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                var l_key int64 = jm_intValue_0(jr_aget(l_keys, l_index))
                _ = l_key
                if (jexc != 0) {
    break
    }
                if jt(jb(l_key != (-1))) {
                    jm_addForRemoval_1__hU(l_gameInput, jm_getInstanceForKey_2__hOI(MultiKeyPressesAI__uget_gameKeyEventFactory(this), this, l_key))
                    if (jexc != 0) {
    break
    }
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func MultiKeyPressesAI__m_toggle_0(this int64) int64 {
        if jt(jm_isTime_1__hL(MultiKeyPressesAI__uget_toggleTimeHelper(this), jgetf_startTime(MultiKeyPressesAI__uget_gameTickTimeDelayHelper(this)))) {
            KeyPressesAI__m_toggle_0(this)
            if (jexc != 0) {
    return 0
    }
            jm_update_0(this)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func MultiKeyPressesAI__m_disable_0(this int64) int64 {
        if jt(jm_isTime_1__hL(MultiKeyPressesAI__uget_toggleTimeHelper(this), jgetf_startTime(MultiKeyPressesAI__uget_gameTickTimeDelayHelper(this)))) {
            KeyPressesAI__m_disable_0(this)
            if (jexc != 0) {
    return 0
    }
            jm_update_0(this)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func MultiKeyPressesAI__m_enable_0(this int64) int64 {
        if jt(jm_isTime_1__hL(MultiKeyPressesAI__uget_toggleTimeHelper(this), jgetf_startTime(MultiKeyPressesAI__uget_gameTickTimeDelayHelper(this)))) {
            KeyPressesAI__m_enable_0(this)
            if (jexc != 0) {
    return 0
    }
            jm_update_0(this)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}

