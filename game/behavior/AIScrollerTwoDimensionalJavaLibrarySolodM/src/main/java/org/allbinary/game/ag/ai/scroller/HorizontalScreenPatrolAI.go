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
// jpackage org.allbinary.game.ag.ai.scroller

// jclass HorizontalScreenPatrolAI extends BasicAI
// jfield HorizontalScreenPatrolAI keyDirection displayInfoSingleton firingX firedIndex MAX_FIRE timeDelayHelper secondaryPlayerQueue sound
var HorizontalScreenPatrolAI__sinit int64 = 0
var HorizontalScreenPatrolAI__sv_SOUND int64 = 0
func HorizontalScreenPatrolAI__sget_SOUND() int64 {
    HorizontalScreenPatrolAI__clinit()
    return HorizontalScreenPatrolAI__sv_SOUND
    return 0
}
func HorizontalScreenPatrolAI__sset_SOUND(v int64) int64 {
    HorizontalScreenPatrolAI__clinit()
    HorizontalScreenPatrolAI__sv_SOUND = v
    return v
    return 0
}
func HorizontalScreenPatrolAI__clinit() int64 {
    if (HorizontalScreenPatrolAI__sinit != 0) {
        return 0
    }
    HorizontalScreenPatrolAI__sinit = 1
    BasicAI__clinit()
    HorizontalScreenPatrolAI__sv_SOUND = jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 433)
    return 0
    return 0
}
func HorizontalScreenPatrolAI__initFields(this int64) int64 {
    HorizontalScreenPatrolAI__uset_keyDirection(this, Canvas__sget_LEFT())
    if (jexc != 0) {
        return 0
    }
    HorizontalScreenPatrolAI__uset_displayInfoSingleton(this, DisplayInfoSingleton__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    HorizontalScreenPatrolAI__uset_firingX(this, jm_getLastHalfWidth_0(HorizontalScreenPatrolAI__uget_displayInfoSingleton(this)))
    if (jexc != 0) {
        return 0
    }
    HorizontalScreenPatrolAI__uset_firedIndex(this, 0)
    if (jexc != 0) {
        return 0
    }
    HorizontalScreenPatrolAI__uset_MAX_FIRE(this, 28)
    if (jexc != 0) {
        return 0
    }
    HorizontalScreenPatrolAI__uset_timeDelayHelper(this, TimeDelayHelper__new_1(240))
    if (jexc != 0) {
        return 0
    }
    HorizontalScreenPatrolAI__uset_secondaryPlayerQueue(this, SecondaryPlayerQueueFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func HorizontalScreenPatrolAI__init_3(this int64, p_hashtable int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    var l_hashtable int64 = p_hashtable
    _ = l_hashtable
    var l_ownerLayerInterface int64 = p_ownerLayerInterface
    _ = l_ownerLayerInterface
    var l_gameInput int64 = p_gameInput
    _ = l_gameInput
        BasicAI__init_2(this, l_ownerLayerInterface, l_gameInput)
        if (jexc != 0) {
    return 0
    }
        HorizontalScreenPatrolAI__initFields(this)
        HorizontalScreenPatrolAI__uset_sound(this, jm_get_1__hO(l_hashtable, HorizontalScreenPatrolAI__sget_SOUND()))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(HorizontalScreenPatrolAI__uget_sound(this) == 0)) {
            jthrow(Exception__new_1(jr_literal(&jls_47147f06d432, "No Sound Provided!!")))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func HorizontalScreenPatrolAI__new_3(p_hashtable int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    HorizontalScreenPatrolAI__clinit()
    var this int64 = jnew(jcid_HorizontalScreenPatrolAI, jsize_HorizontalScreenPatrolAI)
    _ = this
    HorizontalScreenPatrolAI__init_3(this, p_hashtable, p_ownerLayerInterface, p_gameInput)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func HorizontalScreenPatrolAI__m_processAI_1__pO(this int64, p_allBinaryLayerManager int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
        BasicAI__m_processKeyAI_1__hI(this, HorizontalScreenPatrolAI__uget_keyDirection(this))
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isTimeTNT_0(HorizontalScreenPatrolAI__uget_timeDelayHelper(this))) {
            var l_layerInterface int64 = jm_getOwnerLayerInterface_0(this)
            _ = l_layerInterface
            if (jexc != 0) {
    return 0
    }
            var l_currentOwnerLayerX int64 = jm_getXP_0(l_layerInterface)
            _ = l_currentOwnerLayerX
            if (jexc != 0) {
    return 0
    }
            if jt(jb(l_currentOwnerLayerX < ji(0 - jm_getWidth_0(l_layerInterface)))) {
                var l_y int64 = jm_getAbsoluteNextIntAllowZero_1__hI(MyRandomFactory__s_getInstance_0(), 50)
                _ = l_y
                if (jexc != 0) {
    return 0
    }
                jm_setPosition_3__hIII(l_layerInterface, ji(ji(jm_getLastWidth_0(HorizontalScreenPatrolAI__uget_displayInfoSingleton(this)) + jm_getWidth_0(l_layerInterface)) + 50), l_y, jm_getZP_0(l_layerInterface))
                if (jexc != 0) {
    return 0
    }
                HorizontalScreenPatrolAI__uset_firedIndex(this, 0)
                HorizontalScreenPatrolAI__uset_firingX(this, ji(jm_getLastHalfWidth_0(HorizontalScreenPatrolAI__uget_displayInfoSingleton(this)) + jm_getNextInt_1__hI(MyRandomFactory__s_getInstance_0(), jm_getLastHalfWidth_0(HorizontalScreenPatrolAI__uget_displayInfoSingleton(this)))))
                if (jexc != 0) {
    return 0
    }
                jm_add_1__hO(HorizontalScreenPatrolAI__uget_secondaryPlayerQueue(this), HorizontalScreenPatrolAI__uget_sound(this))
                if (jexc != 0) {
    return 0
    }
            }
            if jt(jb(jt(jb(l_currentOwnerLayerX < HorizontalScreenPatrolAI__uget_firingX(this))) && jt(jb(l_currentOwnerLayerX > ji(0 - jm_getWidth_0(l_layerInterface)))))) {
                BasicAI__m_processKeyAI_1__hI(this, Canvas__sget_KEY_NUM1())
                if (jexc != 0) {
    return 0
    }
                var l_gameLayerManager int64 = l_allBinaryLayerManager
                _ = l_gameLayerManager
                var l_FIRE int64 = jishr((ji(jm_getCurrentLevel_0(jm_getGameInfo_0(l_gameLayerManager)) + 12)), 2)
                _ = l_FIRE
                if (jexc != 0) {
    return 0
    }
                if jt(jb(l_FIRE > HorizontalScreenPatrolAI__uget_MAX_FIRE(this))) {
                    l_FIRE = HorizontalScreenPatrolAI__uget_MAX_FIRE(this)
                }
                if jt(jb(HorizontalScreenPatrolAI__uget_firedIndex(this) > l_FIRE)) {
                    HorizontalScreenPatrolAI__uset_firedIndex(this, 0)
                    HorizontalScreenPatrolAI__uset_firingX(this, Integer__sget_MIN_VALUE())
                }
                HorizontalScreenPatrolAI__uset_firedIndex(this, ji(HorizontalScreenPatrolAI__uget_firedIndex(this) + 1))
            }
        }
    return 0
    return 0
}
func HorizontalScreenPatrolAI__m_nextDirection_0(this int64) int64 {
    return 0
    return 0
}
var jls_47147f06d432 int64 = 0

