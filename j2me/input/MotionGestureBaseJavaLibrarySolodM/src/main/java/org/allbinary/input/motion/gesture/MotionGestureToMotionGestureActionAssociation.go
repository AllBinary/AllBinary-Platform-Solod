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
// jpackage org.allbinary.input.motion.gesture

// jclass MotionGestureToMotionGestureActionAssociation extends Object
// jfield MotionGestureToMotionGestureActionAssociation list motionGestureAction
var MotionGestureToMotionGestureActionAssociation__sinit int64 = 0
func MotionGestureToMotionGestureActionAssociation__clinit() int64 {
    if (MotionGestureToMotionGestureActionAssociation__sinit != 0) {
        return 0
    }
    MotionGestureToMotionGestureActionAssociation__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func MotionGestureToMotionGestureActionAssociation__initFields(this int64) int64 {
    return 0
    return 0
}
func MotionGestureToMotionGestureActionAssociation__init_2(this int64, p_list int64, p_commandAction int64) int64 {
    var l_list int64 = p_list
    _ = l_list
    var l_commandAction int64 = p_commandAction
    _ = l_commandAction
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    MotionGestureToMotionGestureActionAssociation__initFields(this)
        MotionGestureToMotionGestureActionAssociation__uset_list(this, l_list)
        MotionGestureToMotionGestureActionAssociation__uset_motionGestureAction(this, l_commandAction)
    return 0
    return 0
}
func MotionGestureToMotionGestureActionAssociation__new_2(p_list int64, p_commandAction int64) int64 {
    MotionGestureToMotionGestureActionAssociation__clinit()
    var this int64 = jnew(jcid_MotionGestureToMotionGestureActionAssociation, jsize_MotionGestureToMotionGestureActionAssociation)
    _ = this
    MotionGestureToMotionGestureActionAssociation__init_2(this, p_list, p_commandAction)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MotionGestureToMotionGestureActionAssociation__m_getMotionGesture_0(this int64) int64 {
        return MotionGestureToMotionGestureActionAssociation__uget_list(this)
    return 0
    return 0
}
func MotionGestureToMotionGestureActionAssociation__m_setMotionGestures_1__pO(this int64, p_list int64) int64 {
    var l_list int64 = p_list
    _ = l_list
        MotionGestureToMotionGestureActionAssociation__uset_list(this, l_list)
    return 0
    return 0
}
func MotionGestureToMotionGestureActionAssociation__m_getCommandAction_0(this int64) int64 {
        return MotionGestureToMotionGestureActionAssociation__uget_motionGestureAction(this)
    return 0
    return 0
}
func MotionGestureToMotionGestureActionAssociation__m_setMotionGestureAction_1__pO(this int64, p_commandAction int64) int64 {
    var l_commandAction int64 = p_commandAction
    _ = l_commandAction
        MotionGestureToMotionGestureActionAssociation__uset_motionGestureAction(this, l_commandAction)
    return 0
    return 0
}
func MotionGestureToMotionGestureActionAssociation__m_isMotionGestureArrayEquals_1__pO(this int64, p_aList int64) int64 {
    var l_aList int64 = p_aList
    _ = l_aList
        var l_size int64 = jm_size_0(l_aList)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_size_0(MotionGestureToMotionGestureActionAssociation__uget_list(this)) != l_size)) {
            return 0
        }
        {
            var l_i int64 = ji(l_size - 1)
        _ = l_i
            var jfirst_N67100 bool = true
_ = jfirst_N67100
            for {
                if (!jfirst_N67100) {
                    l_i = ji(l_i - 1)
                }
                jfirst_N67100 = false
                if (!jt(jb(l_i >= 0))) {
                    break
                }
            if jt(jb(jr_aget(jgetf_objectArray(l_aList), l_i) != jr_aget(jgetf_objectArray(MotionGestureToMotionGestureActionAssociation__uget_list(this)), l_i))) {
                return 0
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return 1
    return 0
    return 0
}

