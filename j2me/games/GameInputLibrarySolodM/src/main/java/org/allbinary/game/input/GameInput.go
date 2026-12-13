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
// jpackage org.allbinary.game.input

// jclass GameInput extends Object
// jfield GameInput logUtil commonStrings gameKeyEventList removalGameKeyEventList isRemoveDuplicateKeyPresses
var GameInput__sinit int64 = 0
func GameInput__clinit() int64 {
    if (GameInput__sinit != 0) {
        return 0
    }
    GameInput__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func GameInput__initFields(this int64) int64 {
    GameInput__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameInput__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameInput__init_2(this int64, p_gameKeyEventList int64, p_removalGameKeyEventList int64) int64 {
    var l_gameKeyEventList int64 = p_gameKeyEventList
    _ = l_gameKeyEventList
    var l_removalGameKeyEventList int64 = p_removalGameKeyEventList
    _ = l_removalGameKeyEventList
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GameInput__initFields(this)
        GameInput__uset_gameKeyEventList(this, l_gameKeyEventList)
        GameInput__uset_removalGameKeyEventList(this, l_removalGameKeyEventList)
        GameInput__uset_isRemoveDuplicateKeyPresses(this, jm_isFeature_1__hU(Features__s_getInstance_0(), jgetf_REMOVE_DUPLICATE_KEY_PRESSES(InputFeatureFactory__s_getInstance_0())))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInput__new_2(p_gameKeyEventList int64, p_removalGameKeyEventList int64) int64 {
    GameInput__clinit()
    var this int64 = jnew(jcid_GameInput, jsize_GameInput)
    _ = this
    GameInput__init_2(this, p_gameKeyEventList, p_removalGameKeyEventList)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameInput__m_add_1__pO(this int64, p_gameKeyEvent int64) int64 {
    var l_gameKeyEvent int64 = p_gameKeyEvent
    _ = l_gameKeyEvent
        if jt(jb(jt(GameInput__uget_isRemoveDuplicateKeyPresses(this)) && jt(jm_contains_1__hO__xGameKeyEvent(GameInput__uget_gameKeyEventList(this), l_gameKeyEvent)))) {
            return 0
        }
        if jt(jb(l_gameKeyEvent != 0)) {
            jm_add_1__hO__xGameKeyEvent(GameInput__uget_gameKeyEventList(this), l_gameKeyEvent)
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_putF_3__hSOS(GameInput__uget_logUtil(this), jr_literal(&jls_f1dc8c326b45, "Danger Passed Null GameKeyEvent"), this, jgetf_ADD(GameInput__uget_commonStrings(this)))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func GameInput__m_addForRemoval_1__pO(this int64, p_gameKeyEvent int64) int64 {
    var l_gameKeyEvent int64 = p_gameKeyEvent
    _ = l_gameKeyEvent
        jm_add_1__hO__xGameKeyEvent(GameInput__uget_removalGameKeyEventList(this), l_gameKeyEvent)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInput__m_isForRemoval_1__pO(this int64, p_gameKeyEvent int64) int64 {
    var l_gameKeyEvent int64 = p_gameKeyEvent
    _ = l_gameKeyEvent
        return jm_contains_1__hO__xGameKeyEvent(GameInput__uget_removalGameKeyEventList(this), l_gameKeyEvent)
    return 0
    return 0
}
func GameInput__m_clear_0(this int64) int64 {
        jm_clear_0(GameInput__uget_gameKeyEventList(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInput__m_removeNonAIInputGameKeyEvents_0(this int64) int64 {
        var l_list int64 = GameInput__uget_gameKeyEventList(this)
        _ = l_list
        var l_gameKeyEvent int64 = 0
        _ = l_gameKeyEvent
        {
            var l_index int64 = jm_size_0(l_list)
        _ = l_index
            var jfirst_N69046 bool = true
_ = jfirst_N69046
            for {
                jfirst_N69046 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            l_gameKeyEvent = jr_aget(jgetf_objectArray(l_list), l_index)
            if (jexc != 0) {
    break
    }
            if jt(jb(jm_getSourceId_0(l_gameKeyEvent) != 1)) {
                jm_removeAt_1__hI(l_list, l_index)
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInput__m_update_0(this int64) int64 {
        var l_removeList int64 = GameInput__uget_removalGameKeyEventList(this)
        _ = l_removeList
        var l_list int64 = GameInput__uget_gameKeyEventList(this)
        _ = l_list
        var l_size int64 = jm_size_0(l_removeList)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69389 bool = true
_ = jfirst_N69389
            for {
                if (!jfirst_N69389) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69389 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            var l_anyType int64 = jr_aget(jgetf_objectArray(l_removeList), l_index)
            _ = l_anyType
            if (jexc != 0) {
    break
    }
            {
                var l_index2 int64 = jm_size_0(l_list)
            _ = l_index2
                var jfirst_N69452 bool = true
_ = jfirst_N69452
                for {
                    jfirst_N69452 = false
                    if (!jt(jb(jr_predec(&l_index2) >= 0))) {
                        break
                    }
                if jt(jb(jr_aget(jgetf_objectArray(l_list), l_index2) == l_anyType)) {
                    jm_removeAt_1__hI(l_list, l_index2)
                    if (jexc != 0) {
    break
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
        jm_clear_0(l_removeList)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInput__m_getRemovalGameKeyEventList_0(this int64) int64 {
        return GameInput__uget_removalGameKeyEventList(this)
    return 0
    return 0
}
func GameInput__m_getGameKeyEventList_0(this int64) int64 {
        return GameInput__uget_gameKeyEventList(this)
    return 0
    return 0
}
var jls_f1dc8c326b45 int64 = 0

