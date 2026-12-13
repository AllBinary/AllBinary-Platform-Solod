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
// jpackage org.allbinary.game.input.motion.action

// jclass GameKeyCompleteMotionGestureInputEventFactory extends Object
// jfield GameKeyCompleteMotionGestureInputEventFactory logUtil eventList
var GameKeyCompleteMotionGestureInputEventFactory__sinit int64 = 0
var GameKeyCompleteMotionGestureInputEventFactory__sv_SINGLETON int64 = 0
func GameKeyCompleteMotionGestureInputEventFactory__sget_SINGLETON() int64 {
    GameKeyCompleteMotionGestureInputEventFactory__clinit()
    return GameKeyCompleteMotionGestureInputEventFactory__sv_SINGLETON
    return 0
}
func GameKeyCompleteMotionGestureInputEventFactory__sset_SINGLETON(v int64) int64 {
    GameKeyCompleteMotionGestureInputEventFactory__clinit()
    GameKeyCompleteMotionGestureInputEventFactory__sv_SINGLETON = v
    return v
    return 0
}
func GameKeyCompleteMotionGestureInputEventFactory__clinit() int64 {
    if (GameKeyCompleteMotionGestureInputEventFactory__sinit != 0) {
        return 0
    }
    GameKeyCompleteMotionGestureInputEventFactory__sinit = 1
    Object__clinit()
    GameKeyCompleteMotionGestureInputEventFactory__sv_SINGLETON = GameKeyCompleteMotionGestureInputEventFactory__new_0()
    return 0
    return 0
}
func GameKeyCompleteMotionGestureInputEventFactory__initFields(this int64) int64 {
    GameKeyCompleteMotionGestureInputEventFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameKeyCompleteMotionGestureInputEventFactory__uset_eventList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameKeyCompleteMotionGestureInputEventFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GameKeyCompleteMotionGestureInputEventFactory__initFields(this)
    return 0
}
func GameKeyCompleteMotionGestureInputEventFactory__new_0() int64 {
    GameKeyCompleteMotionGestureInputEventFactory__clinit()
    var this int64 = jnew(jcid_GameKeyCompleteMotionGestureInputEventFactory, jsize_GameKeyCompleteMotionGestureInputEventFactory)
    _ = this
    GameKeyCompleteMotionGestureInputEventFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameKeyCompleteMotionGestureInputEventFactory__s_getInstance_0() int64 {
    GameKeyCompleteMotionGestureInputEventFactory__clinit()
        return GameKeyCompleteMotionGestureInputEventFactory__sget_SINGLETON()
    return 0
    return 0
}
func GameKeyCompleteMotionGestureInputEventFactory__m_add_1__pO(this int64, p_gameKeyCompleteMotionGestureInputEvent int64) int64 {
    var l_gameKeyCompleteMotionGestureInputEvent int64 = p_gameKeyCompleteMotionGestureInputEvent
    _ = l_gameKeyCompleteMotionGestureInputEvent
        jm_add_1__hO__xGameKeyCompleteMotionGestureInputEvent(GameKeyCompleteMotionGestureInputEventFactory__uget_eventList(this), l_gameKeyCompleteMotionGestureInputEvent)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameKeyCompleteMotionGestureInputEventFactory__m_updateAll_0(this int64) int64 {
        jm_putF_3__hSOS(GameKeyCompleteMotionGestureInputEventFactory__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jgetf_START_LABEL(CommonLabels__s_getInstance_0())), jm_size_0(GameKeyCompleteMotionGestureInputEventFactory__uget_eventList(this)))), this, jr_literal(&jls_3c3a36149898, "updateAll"))
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jm_size_0(GameKeyCompleteMotionGestureInputEventFactory__uget_eventList(this)) - 1)
        _ = l_index
            var jfirst_N68532 bool = true
_ = jfirst_N68532
            for {
                if (!jfirst_N68532) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N68532 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            var l_gameKeyCompleteMotionGestureInputEvent int64 = jr_aget(jgetf_objectArray(GameKeyCompleteMotionGestureInputEventFactory__uget_eventList(this)), l_index)
            _ = l_gameKeyCompleteMotionGestureInputEvent
            if (jexc != 0) {
    break
    }
            jm_update_0(l_gameKeyCompleteMotionGestureInputEvent)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_3c3a36149898 int64 = 0

