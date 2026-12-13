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
// jpackage org.allbinary.input.motion.button

// jclass TouchButtonRecognizer extends Object
// jfield TouchButtonRecognizer logUtil rectangleCollisionUtil upGameKeyEventHandler downGameKeyEventHandler lastPressedTouchButtonInput currentlyPressedTouchButtonSingleton releaseHelper
var TouchButtonRecognizer__sinit int64 = 0
func TouchButtonRecognizer__clinit() int64 {
    if (TouchButtonRecognizer__sinit != 0) {
        return 0
    }
    TouchButtonRecognizer__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func TouchButtonRecognizer__initFields(this int64) int64 {
    TouchButtonRecognizer__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    TouchButtonRecognizer__uset_rectangleCollisionUtil(this, RectangleCollisionUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    TouchButtonRecognizer__uset_upGameKeyEventHandler(this, UpGameKeyEventHandler__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    TouchButtonRecognizer__uset_downGameKeyEventHandler(this, DownGameKeyEventHandler__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    TouchButtonRecognizer__uset_lastPressedTouchButtonInput(this, jgetf_NONE(BasicTouchInputFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    TouchButtonRecognizer__uset_currentlyPressedTouchButtonSingleton(this, CurrentlyPressedTouchButtonSingleton__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TouchButtonRecognizer__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    TouchButtonRecognizer__initFields(this)
        if jt(jm_isMultiTouch_0(TouchScreenFactory__s_getInstance_0())) {
            TouchButtonRecognizer__uset_releaseHelper(this, MultitouchReleaseHelper__new_1(this))
            if (jexc != 0) {
    return 0
    }
        } else {
            TouchButtonRecognizer__uset_releaseHelper(this, ReleaseHelper__new_1(this))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func TouchButtonRecognizer__new_0() int64 {
    TouchButtonRecognizer__clinit()
    var this int64 = jnew(jcid_TouchButtonRecognizer, jsize_TouchButtonRecognizer)
    _ = this
    TouchButtonRecognizer__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TouchButtonRecognizer__m_processRelease_2__pOI(this int64, p_touchButtonInput int64, p_deviceId int64) int64 {
    var l_touchButtonInput int64 = p_touchButtonInput
    _ = l_touchButtonInput
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
        jm_release_2__hOI__xTouchButtonInput_int(TouchButtonRecognizer__uget_releaseHelper(this), l_touchButtonInput, l_deviceId)
        if (jexc != 0) {
    return 0
    }
        var l_gameKeyEvent int64 = jm_getGameKeyEvent_0(l_touchButtonInput)
        _ = l_gameKeyEvent
        if (jexc != 0) {
    return 0
    }
        jm_fireEvent_1__hO__xGameKeyEvent(TouchButtonRecognizer__uget_upGameKeyEventHandler(this), l_gameKeyEvent)
        if (jexc != 0) {
    return 0
    }
        jm_fireEvent_1__hO__xGameKeyEvent(jm_getInstanceForDevice_1__hI(TouchButtonRecognizer__uget_upGameKeyEventHandler(this), l_deviceId), l_gameKeyEvent)
        if (jexc != 0) {
    return 0
    }
        jm_remove_1__hO__xTouchButtonInput(TouchButtonRecognizer__uget_currentlyPressedTouchButtonSingleton(this), l_touchButtonInput)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TouchButtonRecognizer__m_releaseTouchButtonInput_3__pIII(this int64, p_x int64, p_y int64, p_deviceId int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
        var l_touchButtonInput int64 = TouchButtonRecognizer__uget_lastPressedTouchButtonInput(this)
        _ = l_touchButtonInput
        if jt(jm_contains_1__hO__xTouchButtonInput(TouchButtonRecognizer__uget_currentlyPressedTouchButtonSingleton(this), l_touchButtonInput)) {
            TouchButtonRecognizer__uset_lastPressedTouchButtonInput(this, jgetf_NONE(BasicTouchInputFactory__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
            jm_processRelease_2__hOI__xTouchButtonInput_int(this, l_touchButtonInput, l_deviceId)
            if (jexc != 0) {
    return 0
    }
            return 1
        } else {
            var l_list int64 = jm_getList_0(TouchButtonFactory__s_getInstance_0())
            _ = l_list
            if (jexc != 0) {
    return 0
    }
            var l_rectangle int64 = 0
            _ = l_rectangle
            var l_point int64 = 0
            _ = l_point
            var l_touchButton int64 = 0
            _ = l_touchButton
            {
                var l_index int64 = ji(jm_size_0(l_list) - 1)
            _ = l_index
                var jfirst_N70825 bool = true
_ = jfirst_N70825
                for {
                    if (!jfirst_N70825) {
                        l_index = ji(l_index - 1)
                    }
                    jfirst_N70825 = false
                    if (!jt(jb(l_index >= 0))) {
                        break
                    }
                l_touchButton = jr_aget(jgetf_objectArray(l_list), l_index)
                if (jexc != 0) {
    break
    }
                l_rectangle = jm_getRectangle_0(l_touchButton)
                if (jexc != 0) {
    break
    }
                l_point = jm_getPoint_0(l_rectangle)
                if (jexc != 0) {
    break
    }
                if jt(jm_isInside_6__hIIIIII(TouchButtonRecognizer__uget_rectangleCollisionUtil(this), jm_getX_0(l_point), jm_getY_0(l_point), jm_getMaxX_0(l_rectangle), jm_getMaxY_0(l_rectangle), l_x, l_y)) {
                    l_touchButtonInput = jm_getTouchButtonInput_0(l_touchButton)
                    if (jexc != 0) {
    break
    }
                    jm_processRelease_2__hOI__xTouchButtonInput_int(this, l_touchButtonInput, l_deviceId)
                    if (jexc != 0) {
    break
    }
                    return 1
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
        }
        return 0
    return 0
    return 0
}
func TouchButtonRecognizer__m_pressTouchButtonInput_3__pIII(this int64, p_x int64, p_y int64, p_deviceId int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
        var l_list int64 = jm_getList_0(TouchButtonFactory__s_getInstance_0())
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        var l_rectangle int64 = 0
        _ = l_rectangle
        var l_point int64 = 0
        _ = l_point
        var l_touchButton int64 = 0
        _ = l_touchButton
        var l_touchButtonInput int64 = 0
        _ = l_touchButtonInput
        var l_gameKeyEvent int64 = 0
        _ = l_gameKeyEvent
        {
            var l_index int64 = ji(jm_size_0(l_list) - 1)
        _ = l_index
            var jfirst_N71623 bool = true
_ = jfirst_N71623
            for {
                if (!jfirst_N71623) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N71623 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            l_touchButton = jr_aget(jgetf_objectArray(l_list), l_index)
            if (jexc != 0) {
    break
    }
            l_rectangle = jm_getRectangle_0(l_touchButton)
            if (jexc != 0) {
    break
    }
            l_point = jm_getPoint_0(l_rectangle)
            if (jexc != 0) {
    break
    }
            if jt(jm_isInside_6__hIIIIII(TouchButtonRecognizer__uget_rectangleCollisionUtil(this), jm_getX_0(l_point), jm_getY_0(l_point), jm_getMaxX_0(l_rectangle), jm_getMaxY_0(l_rectangle), l_x, l_y)) {
                l_touchButtonInput = jm_getTouchButtonInput_0(l_touchButton)
                if (jexc != 0) {
    break
    }
                if jt(jnot(jm_contains_1__hO__xTouchButtonInput(TouchButtonRecognizer__uget_currentlyPressedTouchButtonSingleton(this), l_touchButtonInput))) {
                    jm_release_2__hOI__xTouchButtonInput_int(TouchButtonRecognizer__uget_releaseHelper(this), l_touchButtonInput, l_deviceId)
                    if (jexc != 0) {
    break
    }
                    TouchButtonRecognizer__uset_lastPressedTouchButtonInput(this, l_touchButtonInput)
                    jm_add_1__hO__xTouchButtonInput(TouchButtonRecognizer__uget_currentlyPressedTouchButtonSingleton(this), l_touchButtonInput)
                    if (jexc != 0) {
    break
    }
                    l_gameKeyEvent = jm_getGameKeyEvent_0(l_touchButtonInput)
                    if (jexc != 0) {
    break
    }
                    jm_fireEvent_1__hO__xGameKeyEvent(TouchButtonRecognizer__uget_downGameKeyEventHandler(this), l_gameKeyEvent)
                    if (jexc != 0) {
    break
    }
                    jm_fireEvent_1__hO__xGameKeyEvent(jm_getInstanceForDevice_1__hI(TouchButtonRecognizer__uget_downGameKeyEventHandler(this), l_deviceId), l_gameKeyEvent)
                    if (jexc != 0) {
    break
    }
                }
                return 1
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return 0
    return 0
    return 0
}

