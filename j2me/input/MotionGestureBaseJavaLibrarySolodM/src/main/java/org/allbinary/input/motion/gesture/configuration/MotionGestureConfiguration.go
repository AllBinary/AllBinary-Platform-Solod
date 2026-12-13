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
// jpackage org.allbinary.input.motion.gesture.configuration

// jclass MotionGestureConfiguration extends Object
// jfield MotionGestureConfiguration diagonalMotionGestureAllowed diagonalTolerance minimumMotionGesture button color executingActions mouseButtonMask activeCommands
var MotionGestureConfiguration__sinit int64 = 0
func MotionGestureConfiguration__clinit() int64 {
    if (MotionGestureConfiguration__sinit != 0) {
        return 0
    }
    MotionGestureConfiguration__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func MotionGestureConfiguration__initFields(this int64) int64 {
    MotionGestureConfiguration__uset_diagonalMotionGestureAllowed(this, 1)
    if (jexc != 0) {
        return 0
    }
    MotionGestureConfiguration__uset_diagonalTolerance(this, 7)
    if (jexc != 0) {
        return 0
    }
    MotionGestureConfiguration__uset_minimumMotionGesture(this, 9)
    if (jexc != 0) {
        return 0
    }
    MotionGestureConfiguration__uset_button(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    MotionGestureConfiguration__uset_color(this, jgetf_BLUE(BasicColorFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    MotionGestureConfiguration__uset_executingActions(this, 1)
    if (jexc != 0) {
        return 0
    }
    MotionGestureConfiguration__uset_mouseButtonMask(this, 0)
    if (jexc != 0) {
        return 0
    }
    MotionGestureConfiguration__uset_activeCommands(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func MotionGestureConfiguration__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    MotionGestureConfiguration__initFields(this)
    return 0
    return 0
}
func MotionGestureConfiguration__new_0() int64 {
    MotionGestureConfiguration__clinit()
    var this int64 = jnew(jcid_MotionGestureConfiguration, jsize_MotionGestureConfiguration)
    _ = this
    MotionGestureConfiguration__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MotionGestureConfiguration__m_addMotionGestureAction_2__pOO(this int64, p_list int64, p_commandAction int64) int64 {
    var l_list int64 = p_list
    _ = l_list
    var l_commandAction int64 = p_commandAction
    _ = l_commandAction
        jm_add_1__hO__xMotionGestureToMotionGestureActionAssociation(MotionGestureConfiguration__uget_activeCommands(this), MotionGestureToMotionGestureActionAssociation__new_2(l_list, l_commandAction))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MotionGestureConfiguration__m_clearMotionGestureAction_0(this int64) int64 {
        jm_clear_0(MotionGestureConfiguration__uget_activeCommands(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MotionGestureConfiguration__m_getAssociateCommandActionsList_0(this int64) int64 {
        return MotionGestureConfiguration__uget_activeCommands(this)
    return 0
    return 0
}
func MotionGestureConfiguration__m_isDiagonalMotionGestureAllowed_0(this int64) int64 {
        return MotionGestureConfiguration__uget_diagonalMotionGestureAllowed(this)
    return 0
    return 0
}
func MotionGestureConfiguration__m_isExecutingActionsAllowed_0(this int64) int64 {
        return MotionGestureConfiguration__uget_executingActions(this)
    return 0
    return 0
}
func MotionGestureConfiguration__m_setExecutingActionsAllowed_1__pZ(this int64, p_executingActionAllowed int64) int64 {
    var l_executingActionAllowed int64 = p_executingActionAllowed
    _ = l_executingActionAllowed
        MotionGestureConfiguration__uset_executingActions(this, l_executingActionAllowed)
    return 0
    return 0
}
func MotionGestureConfiguration__m_setDiagonalMotionGestureAllowed_1__pZ(this int64, p_diagonalMotionGestureAllowed int64) int64 {
    var l_diagonalMotionGestureAllowed int64 = p_diagonalMotionGestureAllowed
    _ = l_diagonalMotionGestureAllowed
        MotionGestureConfiguration__uset_diagonalMotionGestureAllowed(this, l_diagonalMotionGestureAllowed)
    return 0
    return 0
}
func MotionGestureConfiguration__m_getDiagonalTolerance_0(this int64) int64 {
        return MotionGestureConfiguration__uget_diagonalTolerance(this)
    return 0
    return 0
}
func MotionGestureConfiguration__m_setDiagonalTolerance_1__pI(this int64, p_diagonalTolerance int64) int64 {
    var l_diagonalTolerance int64 = p_diagonalTolerance
    _ = l_diagonalTolerance
        MotionGestureConfiguration__uset_diagonalTolerance(this, l_diagonalTolerance)
    return 0
    return 0
}
func MotionGestureConfiguration__m_getMinimumMotionGesture_0(this int64) int64 {
        return MotionGestureConfiguration__uget_minimumMotionGesture(this)
    return 0
    return 0
}
func MotionGestureConfiguration__m_setMinimumMotionGesture_1__pI(this int64, p_minimumMotionGesture int64) int64 {
    var l_minimumMotionGesture int64 = p_minimumMotionGesture
    _ = l_minimumMotionGesture
        MotionGestureConfiguration__uset_minimumMotionGesture(this, l_minimumMotionGesture)
    return 0
    return 0
}
func MotionGestureConfiguration__m_getButton_0(this int64) int64 {
        return MotionGestureConfiguration__uget_button(this)
    return 0
    return 0
}
func MotionGestureConfiguration__m_setButton_1__pS(this int64, p_button int64) int64 {
    var l_button int64 = p_button
    _ = l_button
        MotionGestureConfiguration__uset_button(this, l_button)
    return 0
    return 0
}
func MotionGestureConfiguration__m_getColor_0(this int64) int64 {
        return MotionGestureConfiguration__uget_color(this)
    return 0
    return 0
}
func MotionGestureConfiguration__m_setColor_1__pO(this int64, p_color int64) int64 {
    var l_color int64 = p_color
    _ = l_color
        MotionGestureConfiguration__uset_color(this, l_color)
    return 0
    return 0
}
func MotionGestureConfiguration__m_getMouseButtonMask_0(this int64) int64 {
        return MotionGestureConfiguration__uget_mouseButtonMask(this)
    return 0
    return 0
}
func MotionGestureConfiguration__m_setMouseButtonMask_1__pI(this int64, p_mouseButtonMask int64) int64 {
    var l_mouseButtonMask int64 = p_mouseButtonMask
    _ = l_mouseButtonMask
        MotionGestureConfiguration__uset_mouseButtonMask(this, l_mouseButtonMask)
    return 0
    return 0
}

