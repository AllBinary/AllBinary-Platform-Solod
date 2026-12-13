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
// jpackage org.allbinary.input.motion

// jclass AllMotionRecognizer extends MotionRecognizer
// jfield AllMotionRecognizer logUtil motionGestureRecognizer touchButtonProcessing touchButtonRecognizer id lastX lastY
var AllMotionRecognizer__sinit int64 = 0
var AllMotionRecognizer__sv_index int64 = 0
func AllMotionRecognizer__sget_index() int64 {
    AllMotionRecognizer__clinit()
    return AllMotionRecognizer__sv_index
    return 0
}
func AllMotionRecognizer__sset_index(v int64) int64 {
    AllMotionRecognizer__clinit()
    AllMotionRecognizer__sv_index = v
    return v
    return 0
}
var AllMotionRecognizer__sv_pointCircularPool int64 = 0
func AllMotionRecognizer__sget_pointCircularPool() int64 {
    AllMotionRecognizer__clinit()
    return AllMotionRecognizer__sv_pointCircularPool
    return 0
}
func AllMotionRecognizer__sset_pointCircularPool(v int64) int64 {
    AllMotionRecognizer__clinit()
    AllMotionRecognizer__sv_pointCircularPool = v
    return v
    return 0
}
func AllMotionRecognizer__clinit() int64 {
    if (AllMotionRecognizer__sinit != 0) {
        return 0
    }
    AllMotionRecognizer__sinit = 1
    MotionRecognizer__clinit()
    AllMotionRecognizer__sv_index = 0
    AllMotionRecognizer__sv_pointCircularPool = GPointCircularPool__new_1(40)
    return 0
    return 0
}
func AllMotionRecognizer__initFields(this int64) int64 {
    AllMotionRecognizer__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    AllMotionRecognizer__uset_touchButtonProcessing(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AllMotionRecognizer__init_0(this int64) int64 {
    MotionRecognizer__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AllMotionRecognizer__initFields(this)
        AllMotionRecognizer__uset_id(this, ji(AllMotionRecognizer__sset_index(ji(AllMotionRecognizer__sget_index() + 1)) - 1))
        AllMotionRecognizer__uset_motionGestureRecognizer(this, MotionGestureRecognizer__new_1(AllMotionRecognizer__uget_id(this)))
        if (jexc != 0) {
    return 0
    }
        AllMotionRecognizer__uset_touchButtonRecognizer(this, TouchButtonRecognizer__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllMotionRecognizer__new_0() int64 {
    AllMotionRecognizer__clinit()
    var this int64 = jnew(jcid_AllMotionRecognizer, jsize_AllMotionRecognizer)
    _ = this
    AllMotionRecognizer__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AllMotionRecognizer__m_processStartMotionEvent_4__pIIII(this int64, p_x int64, p_y int64, p_deviceId int64, p_modifiers int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
    var l_modifiers int64 = p_modifiers
    _ = l_modifiers
        if jt(jm_pressTouchButtonInput_3__hIII(AllMotionRecognizer__uget_touchButtonRecognizer(this), l_x, l_y, l_deviceId)) {
            AllMotionRecognizer__uset_touchButtonProcessing(this, 1)
        }
        if jt(jnot(AllMotionRecognizer__uget_touchButtonProcessing(this))) {
            var l_point int64 = jm_getNextInstance_0(AllMotionRecognizer__sget_pointCircularPool())
            _ = l_point
            if (jexc != 0) {
    return 0
    }
            jm_setX_1__hI(l_point, l_x)
            if (jexc != 0) {
    return 0
    }
            jm_setY_1__hI(l_point, l_y)
            if (jexc != 0) {
    return 0
    }
            jm_processPressedMotionEvent_3__hOII__xCustomGPoint_int_int(AllMotionRecognizer__uget_motionGestureRecognizer(this), l_point, l_deviceId, l_modifiers)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func AllMotionRecognizer__m_processEndMotionEvent_4__pIIII(this int64, p_x int64, p_y int64, p_deviceId int64, p_modifiers int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
    var l_modifiers int64 = p_modifiers
    _ = l_modifiers
        if jt(jm_releaseTouchButtonInput_3__hIII(AllMotionRecognizer__uget_touchButtonRecognizer(this), l_x, l_y, l_deviceId)) {
        }
        if jt(jnot(AllMotionRecognizer__uget_touchButtonProcessing(this))) {
            var l_point int64 = jm_getNextInstance_0(AllMotionRecognizer__sget_pointCircularPool())
            _ = l_point
            if (jexc != 0) {
    return 0
    }
            jm_setX_1__hI(l_point, l_x)
            if (jexc != 0) {
    return 0
    }
            jm_setY_1__hI(l_point, l_y)
            if (jexc != 0) {
    return 0
    }
            jm_processReleasedMotionEvent_3__hOII__xCustomGPoint_int_int(AllMotionRecognizer__uget_motionGestureRecognizer(this), l_point, l_deviceId, l_modifiers)
            if (jexc != 0) {
    return 0
    }
        }
        if jt(AllMotionRecognizer__uget_touchButtonProcessing(this)) {
            AllMotionRecognizer__uset_touchButtonProcessing(this, 0)
        }
    return 0
    return 0
}
func AllMotionRecognizer__m_processDraggedMotionEvent_4__pIIII(this int64, p_x int64, p_y int64, p_deviceId int64, p_modifiers int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
    var l_modifiers int64 = p_modifiers
    _ = l_modifiers
        if jt(AllMotionRecognizer__uget_touchButtonProcessing(this)) {
            jm_pressTouchButtonInput_3__hIII(AllMotionRecognizer__uget_touchButtonRecognizer(this), l_x, l_y, l_deviceId)
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jnot(AllMotionRecognizer__uget_touchButtonProcessing(this))) {
            var l_point int64 = jm_getNextInstance_0(AllMotionRecognizer__sget_pointCircularPool())
            _ = l_point
            if (jexc != 0) {
    return 0
    }
            jm_setX_1__hI(l_point, l_x)
            if (jexc != 0) {
    return 0
    }
            jm_setY_1__hI(l_point, l_y)
            if (jexc != 0) {
    return 0
    }
            jm_processDraggedMotionEvent_3__hOII__xCustomGPoint_int_int(AllMotionRecognizer__uget_motionGestureRecognizer(this), l_point, l_deviceId, l_modifiers)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func AllMotionRecognizer__m_processMovedMotionEvent_4__pIIII(this int64, p_x int64, p_y int64, p_deviceId int64, p_modifiers int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
    var l_modifiers int64 = p_modifiers
    _ = l_modifiers
        if jt(jb(jt(jb(l_x != AllMotionRecognizer__uget_lastX(this))) || jt(jb(l_y != AllMotionRecognizer__uget_lastY(this))))) {
            AllMotionRecognizer__uset_lastX(this, l_x)
            AllMotionRecognizer__uset_lastY(this, l_y)
            var l_point int64 = jm_getNextInstance_0(AllMotionRecognizer__sget_pointCircularPool())
            _ = l_point
            if (jexc != 0) {
    return 0
    }
            jm_setX_1__hI(l_point, l_x)
            if (jexc != 0) {
    return 0
    }
            jm_setY_1__hI(l_point, l_y)
            if (jexc != 0) {
    return 0
    }
            jm_processMovedMotionEvent_3__hOII__xCustomGPoint_int_int(AllMotionRecognizer__uget_motionGestureRecognizer(this), l_point, l_deviceId, l_modifiers)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func AllMotionRecognizer__m_processScrolledMotionEvent_4__pIIII(this int64, p_x int64, p_y int64, p_deviceId int64, p_modifiers int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
    var l_modifiers int64 = p_modifiers
    _ = l_modifiers
        var l_point int64 = jm_getNextInstance_0(AllMotionRecognizer__sget_pointCircularPool())
        _ = l_point
        if (jexc != 0) {
    return 0
    }
        jm_setX_1__hI(l_point, l_x)
        if (jexc != 0) {
    return 0
    }
        jm_setY_1__hI(l_point, l_y)
        if (jexc != 0) {
    return 0
    }
        jm_processScrolledMotionEvent_3__hOII__xCustomGPoint_int_int(AllMotionRecognizer__uget_motionGestureRecognizer(this), l_point, l_deviceId, l_modifiers)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllMotionRecognizer__m_getMotionGestureRecognizer_0(this int64) int64 {
        return AllMotionRecognizer__uget_motionGestureRecognizer(this)
    return 0
    return 0
}

