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
// jpackage org.allbinary.business.advertisement

// jclass AdConfiguration extends Object
// jfield AdConfiguration INNERACTIVE LEADBOLT ADMOB
var AdConfiguration__sinit int64 = 0
func AdConfiguration__clinit() int64 {
    if (AdConfiguration__sinit != 0) {
        return 0
    }
    AdConfiguration__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func AdConfiguration__initFields(this int64) int64 {
    return 0
    return 0
}
func AdConfiguration__init_1(this int64, p_advertIdArray int64) int64 {
    var l_advertIdArray int64 = p_advertIdArray
    _ = l_advertIdArray
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AdConfiguration__initFields(this)
        AdConfiguration__uset_INNERACTIVE(this, jr_aget(l_advertIdArray, 0))
        if (jexc != 0) {
    return 0
    }
        AdConfiguration__uset_ADMOB(this, jr_aget(l_advertIdArray, 1))
        if (jexc != 0) {
    return 0
    }
        AdConfiguration__uset_LEADBOLT(this, jr_aget(l_advertIdArray, 2))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AdConfiguration__new_1(p_advertIdArray int64) int64 {
    AdConfiguration__clinit()
    var this int64 = jnew(jcid_AdConfiguration, jsize_AdConfiguration)
    _ = this
    AdConfiguration__init_1(this, p_advertIdArray)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AdConfiguration__m_getValidAdSpots_0(this int64) int64 {
        return jr_newArray(0)
    return 0
    return 0
}
func AdConfiguration__m_process_1__pO(this int64, p_gameState int64) int64 {
    var l_gameState int64 = p_gameState
    _ = l_gameState
    return 0
    return 0
}
func AdConfiguration__m_processDemo_1__pI(this int64, p_state int64) int64 {
    var l_state int64 = p_state
    _ = l_state
    return 0
    return 0
}
func AdConfiguration__m_setShowAds_0(this int64) int64 {
    return 0
    return 0
}
func AdConfiguration__m_setToggleAds_1__pZ(this int64, p_showAds int64) int64 {
    var l_showAds int64 = p_showAds
    _ = l_showAds
    return 0
    return 0
}
func AdConfiguration__m_isShowAds_0(this int64) int64 {
        return 1
    return 0
    return 0
}

