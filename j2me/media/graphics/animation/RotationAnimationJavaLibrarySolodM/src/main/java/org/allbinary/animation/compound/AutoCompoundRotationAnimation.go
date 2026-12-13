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
// jpackage org.allbinary.animation.compound

// jclass AutoCompoundRotationAnimation extends RotationAnimation implements CompoundAnimationInterface
// jfield AutoCompoundRotationAnimation animationInterfaceArray
var AutoCompoundRotationAnimation__sinit int64 = 0
func AutoCompoundRotationAnimation__clinit() int64 {
    if (AutoCompoundRotationAnimation__sinit != 0) {
        return 0
    }
    AutoCompoundRotationAnimation__sinit = 1
    RotationAnimation__clinit()
    return 0
    return 0
}
func AutoCompoundRotationAnimation__initFields(this int64) int64 {
    return 0
    return 0
}
func AutoCompoundRotationAnimation__init_2(this int64, p_animationInterfaceArray int64, p_animationBehavior int64) int64 {
    var l_animationInterfaceArray int64 = p_animationInterfaceArray
    _ = l_animationInterfaceArray
    var l_animationBehavior int64 = p_animationBehavior
    _ = l_animationBehavior
        RotationAnimation__init_3(this, AngleInfo__s_getInstance_1__hI(jgetf_QUARTER_TOTAL_ANGLE(AngleFactory__s_getInstance_0())), CircularIndexUtil__s_createInstance_1__hI(4), l_animationBehavior)
        if (jexc != 0) {
    return 0
    }
        AutoCompoundRotationAnimation__initFields(this)
        AutoCompoundRotationAnimation__uset_animationInterfaceArray(this, l_animationInterfaceArray)
        AutoCompoundRotationAnimation__uset_circularIndexUtil(this, CircularIndexUtil__s_createInstance_1__hI(jr_alen(AutoCompoundRotationAnimation__uget_animationInterfaceArray(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AutoCompoundRotationAnimation__new_2(p_animationInterfaceArray int64, p_animationBehavior int64) int64 {
    AutoCompoundRotationAnimation__clinit()
    var this int64 = jnew(jcid_AutoCompoundRotationAnimation, jsize_AutoCompoundRotationAnimation)
    _ = this
    AutoCompoundRotationAnimation__init_2(this, p_animationInterfaceArray, p_animationBehavior)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AutoCompoundRotationAnimation__m_setFrame_1__pI(this int64, p_index int64) int64 {
    var l_index int64 = p_index
    _ = l_index
        jm_setFrame_1__hI(jr_aget(AutoCompoundRotationAnimation__uget_animationInterfaceArray(this), jm_getIndex_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this))), l_index)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_getFrame_0(this int64) int64 {
        return jm_getFrame_0(jr_aget(AutoCompoundRotationAnimation__uget_animationInterfaceArray(this), jm_getIndex_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this))))
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_getAnimationSize_0(this int64) int64 {
        return jm_getAnimationSize_0(jr_aget(AutoCompoundRotationAnimation__uget_animationInterfaceArray(this), jm_getIndex_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this))))
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_getSize_0(this int64) int64 {
        return jm_getSize_0(jr_aget(AutoCompoundRotationAnimation__uget_animationInterfaceArray(this), jm_getIndex_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this))))
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_previousFrame_0(this int64) int64 {
        jm_previous_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this))
        if (jexc != 0) {
    return 0
    }
        jm_previousFrame_0(jr_aget(AutoCompoundRotationAnimation__uget_animationInterfaceArray(this), jm_getIndex_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_nextFrame_0(this int64) int64 {
        jm_next_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this))
        if (jexc != 0) {
    return 0
    }
        jm_nextFrame_0(jr_aget(AutoCompoundRotationAnimation__uget_animationInterfaceArray(this), jm_getIndex_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_previousRotation_0(this int64) int64 {
        jm_previousRotation_0(jr_aget(AutoCompoundRotationAnimation__uget_animationInterfaceArray(this), jm_getIndex_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_nextRotation_0(this int64) int64 {
        jm_nextRotation_0(jr_aget(AutoCompoundRotationAnimation__uget_animationInterfaceArray(this), jm_getIndex_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_setSequence_1__pA(this int64, p_sequence int64) int64 {
    var l_sequence int64 = p_sequence
    _ = l_sequence
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_getSequence_0(this int64) int64 {
        return PrimitiveIntUtil__s_getArrayInstance_0()
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_paintXY_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_paintXY_3__hOII__xGraphics_int_int(jr_aget(AutoCompoundRotationAnimation__uget_animationInterfaceArray(this), jm_getIndex_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this))), l_graphics, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_paintThreedXYZ_4__pOIII(this int64, p_graphics int64, p_x int64, p_y int64, p_z int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_z int64 = p_z
    _ = l_z
        jm_paintThreedXYZ_4__hOIII__xGraphics_int_int_int(jr_aget(AutoCompoundRotationAnimation__uget_animationInterfaceArray(this), jm_getIndex_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this))), l_graphics, l_x, l_y, l_z)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_getCurrentAnimation_0(this int64) int64 {
        return jr_aget(AutoCompoundRotationAnimation__uget_animationInterfaceArray(this), jm_getIndex_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this)))
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_nextAnimation_0(this int64) int64 {
        var l_frame int64 = jm_getFrame_0(this)
        _ = l_frame
        if (jexc != 0) {
    return 0
    }
        jm_next_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this))
        if (jexc != 0) {
    return 0
    }
        jm_setFrame_1__hI(this, l_frame)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_previousAnimation_0(this int64) int64 {
        var l_frame int64 = jm_getFrame_0(this)
        _ = l_frame
        if (jexc != 0) {
    return 0
    }
        jm_previous_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this))
        if (jexc != 0) {
    return 0
    }
        jm_setFrame_1__hI(this, l_frame)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_setAnimation_1__pI(this int64, p_index int64) int64 {
    var l_index int64 = p_index
    _ = l_index
        var l_frame int64 = jm_getFrame_0(this)
        _ = l_frame
        if (jexc != 0) {
    return 0
    }
        jm_setIndex_1__hI(AutoCompoundRotationAnimation__uget_circularIndexUtil(this), l_index)
        if (jexc != 0) {
    return 0
    }
        jm_setFrame_1__hI(this, l_frame)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_setFrameByDirection_1__pO(this int64, p_direction int64) int64 {
    var l_direction int64 = p_direction
    _ = l_direction
        jm_setFrameByDirection_1__hO__xDirection(jr_aget(AutoCompoundRotationAnimation__uget_animationInterfaceArray(this), jm_getIndex_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this))), l_direction)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_setFrameToAngle_1__pO(this int64, p_angle int64) int64 {
    var l_angle int64 = p_angle
    _ = l_angle
        jm_setFrameToAngle_1__hO__xAngle(jr_aget(AutoCompoundRotationAnimation__uget_animationInterfaceArray(this), jm_getIndex_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this))), l_angle)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_adjustFrameToAngle_1__pO(this int64, p_newAngle int64) int64 {
    var l_newAngle int64 = p_newAngle
    _ = l_newAngle
        jm_adjustFrame_1__hI(this, jm_getValue_0(l_newAngle))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_adjustFrame_1__pI(this int64, p_angle int64) int64 {
    var l_angle int64 = p_angle
    _ = l_angle
        jm_adjustFrame_1__hI(jr_aget(AutoCompoundRotationAnimation__uget_animationInterfaceArray(this), jm_getIndex_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this))), l_angle)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_getAngleInfoP_0(this int64) int64 {
        return jm_getAngleInfoP_0(jr_aget(AutoCompoundRotationAnimation__uget_animationInterfaceArray(this), jm_getIndex_0(AutoCompoundRotationAnimation__uget_circularIndexUtil(this))))
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_getAnimationInterfaceArray_0(this int64) int64 {
        return AutoCompoundRotationAnimation__uget_animationInterfaceArray(this)
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_setAnimationInterfaceArray_1__pA(this int64, p_animationInterfaceArray int64) int64 {
    var l_animationInterfaceArray int64 = p_animationInterfaceArray
    _ = l_animationInterfaceArray
        AutoCompoundRotationAnimation__uset_animationInterfaceArray(this, l_animationInterfaceArray)
    return 0
    return 0
}
func AutoCompoundRotationAnimation__m_set_1__pO(this int64, p_gl int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
        {
            var l_index int64 = jr_alen(AutoCompoundRotationAnimation__uget_animationInterfaceArray(this))
        _ = l_index
            var jfirst_N71643 bool = true
_ = jfirst_N71643
            for {
                jfirst_N71643 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            jm_set_1__hO__xGL(jr_aget(AutoCompoundRotationAnimation__uget_animationInterfaceArray(this), l_index), l_gl)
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

