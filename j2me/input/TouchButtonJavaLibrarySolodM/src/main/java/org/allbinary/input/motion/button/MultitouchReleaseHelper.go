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

// jclass MultitouchReleaseHelper extends ReleaseHelper
var MultitouchReleaseHelper__sinit int64 = 0
func MultitouchReleaseHelper__clinit() int64 {
    if (MultitouchReleaseHelper__sinit != 0) {
        return 0
    }
    MultitouchReleaseHelper__sinit = 1
    ReleaseHelper__clinit()
    return 0
    return 0
}
func MultitouchReleaseHelper__initFields(this int64) int64 {
    return 0
    return 0
}
func MultitouchReleaseHelper__init_1(this int64, p_touchButtonRecognizer int64) int64 {
    var l_touchButtonRecognizer int64 = p_touchButtonRecognizer
    _ = l_touchButtonRecognizer
        ReleaseHelper__init_1(this, l_touchButtonRecognizer)
        if (jexc != 0) {
    return 0
    }
        MultitouchReleaseHelper__initFields(this)
    return 0
    return 0
}
func MultitouchReleaseHelper__new_1(p_touchButtonRecognizer int64) int64 {
    MultitouchReleaseHelper__clinit()
    var this int64 = jnew(jcid_MultitouchReleaseHelper, jsize_MultitouchReleaseHelper)
    _ = this
    MultitouchReleaseHelper__init_1(this, p_touchButtonRecognizer)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MultitouchReleaseHelper__m_release_2__pOI(this int64, p_touchButtonInput int64, p_deviceId int64) int64 {
    var l_touchButtonInput int64 = p_touchButtonInput
    _ = l_touchButtonInput
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
        var l_cancelTouchButtonInput int64 = jm_getCancel_1__hO__xTouchButtonInput(CancelTouchButtonInputFactory__s_getInstance_0(), l_touchButtonInput)
        _ = l_cancelTouchButtonInput
        if (jexc != 0) {
    return 0
    }
        var l_nextTouchButtonInput int64 = 0
        _ = l_nextTouchButtonInput
        var l_gameKeyEvent int64 = 0
        _ = l_gameKeyEvent
        {
            var l_index int64 = ji(jm_size_0(jgetf_currentlyPressedTouchButtonSingleton(MultitouchReleaseHelper__uget_touchButtonRecognizer(this))) - 1)
        _ = l_index
            var jfirst_N67291 bool = true
_ = jfirst_N67291
            for {
                if (!jfirst_N67291) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N67291 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            l_nextTouchButtonInput = jm_get_1__hI(jgetf_currentlyPressedTouchButtonSingleton(MultitouchReleaseHelper__uget_touchButtonRecognizer(this)), l_index)
            if (jexc != 0) {
    break
    }
            if jt(jb(l_cancelTouchButtonInput == l_nextTouchButtonInput)) {
                l_gameKeyEvent = jm_getGameKeyEvent_0(l_nextTouchButtonInput)
                if (jexc != 0) {
    break
    }
                jm_fireEvent_1__hO__xGameKeyEvent(jgetf_upGameKeyEventHandler(MultitouchReleaseHelper__uget_touchButtonRecognizer(this)), l_gameKeyEvent)
                if (jexc != 0) {
    break
    }
                jm_fireEvent_1__hO__xGameKeyEvent(jm_getInstanceForDevice_1__hI(jgetf_upGameKeyEventHandler(MultitouchReleaseHelper__uget_touchButtonRecognizer(this)), l_deviceId), l_gameKeyEvent)
                if (jexc != 0) {
    break
    }
                jm_removeAt_1__hI(jgetf_currentlyPressedTouchButtonSingleton(MultitouchReleaseHelper__uget_touchButtonRecognizer(this)), l_index)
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

