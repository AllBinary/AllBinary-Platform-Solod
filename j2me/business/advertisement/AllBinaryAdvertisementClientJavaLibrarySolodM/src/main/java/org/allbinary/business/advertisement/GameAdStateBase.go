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
// jpackage org.allbinary.business.advertisement

// jclass GameAdStateBase extends Object
// jfield GameAdStateBase adConfigurationP advertisementsP okayToShowAdsP
var GameAdStateBase__sinit int64 = 0
func GameAdStateBase__clinit() int64 {
    if (GameAdStateBase__sinit != 0) {
        return 0
    }
    GameAdStateBase__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func GameAdStateBase__initFields(this int64) int64 {
    GameAdStateBase__uset_advertisementsP(this, Advertisements__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameAdStateBase__init_1(this int64, p_adConfiguration int64) int64 {
    var l_adConfiguration int64 = p_adConfiguration
    _ = l_adConfiguration
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GameAdStateBase__initFields(this)
        GameAdStateBase__uset_adConfigurationP(this, l_adConfiguration)
    return 0
    return 0
}
func GameAdStateBase__new_1(p_adConfiguration int64) int64 {
    GameAdStateBase__clinit()
    var this int64 = jnew(jcid_GameAdStateBase, jsize_GameAdStateBase)
    _ = this
    GameAdStateBase__init_1(this, p_adConfiguration)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameAdStateBase__m_initViewArray_1__pA(this int64, p_viewArray int64) int64 {
    var l_viewArray int64 = p_viewArray
    _ = l_viewArray
    return 0
    return 0
}
func GameAdStateBase__m_onStart_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        jm_init_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameAdStateBase__m_init_0(this int64) int64 {
    return 0
    return 0
}
func GameAdStateBase__m_isShowingAtLocation_1__pI(this int64, p_location int64) int64 {
    var l_location int64 = p_location
    _ = l_location
        return 0
    return 0
    return 0
}
func GameAdStateBase__m_isShowingAt_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func GameAdStateBase__m_show_0(this int64) int64 {
    return 0
    return 0
}
func GameAdStateBase__m_hide_0(this int64) int64 {
    return 0
    return 0
}
func GameAdStateBase__m_onEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        ForcedLogUtil__s_log_2__hSO(jgetf_PERFORMANCE_MESSAGE(EventStrings__s_getInstance_0()), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameAdStateBase__m_processAdState_2__pOO(this int64, p_gameState int64, p_gameType int64) int64 {
    var l_gameState int64 = p_gameState
    _ = l_gameState
    var l_gameType int64 = p_gameType
    _ = l_gameType
    return 0
    return 0
}
func GameAdStateBase__m_processPageAdState_0(this int64) int64 {
    return 0
    return 0
}
func GameAdStateBase__m_playingAdState_0(this int64) int64 {
    return 0
    return 0
}
func GameAdStateBase__m_playingAdStateWH_2__pII(this int64, p_width int64, p_height int64) int64 {
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    return 0
    return 0
}
func GameAdStateBase__m_notPlayingAdState_0(this int64) int64 {
    return 0
    return 0
}
func GameAdStateBase__m_setGameIsReady_1__pZ(this int64, p_gameIsReady int64) int64 {
    var l_gameIsReady int64 = p_gameIsReady
    _ = l_gameIsReady
    return 0
    return 0
}
func GameAdStateBase__m_isGameIsReady_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func GameAdStateBase__m_getAdvertisements_0(this int64) int64 {
        return GameAdStateBase__uget_advertisementsP(this)
    return 0
    return 0
}
func GameAdStateBase__m_getAdConfiguration_0(this int64) int64 {
        return GameAdStateBase__uget_adConfigurationP(this)
    return 0
    return 0
}
func GameAdStateBase__m_isOkayToShowPageAd_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func GameAdStateBase__m_setOkayToShowAds_1__pZ(this int64, p_okayToShowAds int64) int64 {
    var l_okayToShowAds int64 = p_okayToShowAds
    _ = l_okayToShowAds
        GameAdStateBase__uset_okayToShowAdsP(this, l_okayToShowAds)
    return 0
    return 0
}
func GameAdStateBase__m_isOkayToShowAds_0(this int64) int64 {
        return GameAdStateBase__uget_okayToShowAdsP(this)
    return 0
    return 0
}
func GameAdStateBase__m_isEnabled_0(this int64) int64 {
        return 0
    return 0
    return 0
}

