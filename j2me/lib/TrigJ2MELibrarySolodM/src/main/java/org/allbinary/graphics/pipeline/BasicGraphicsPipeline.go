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
// jpackage org.allbinary.graphics.pipeline

// jclass BasicGraphicsPipeline extends Object
// jfield BasicGraphicsPipeline pointBasicArrayList noDecimalTrigTable
var BasicGraphicsPipeline__sinit int64 = 0
func BasicGraphicsPipeline__clinit() int64 {
    if (BasicGraphicsPipeline__sinit != 0) {
        return 0
    }
    BasicGraphicsPipeline__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func BasicGraphicsPipeline__initFields(this int64) int64 {
    BasicGraphicsPipeline__uset_noDecimalTrigTable(this, NoDecimalTrigTable__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicGraphicsPipeline__init_1(this int64, p_points int64) int64 {
    var l_points int64 = p_points
    _ = l_points
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicGraphicsPipeline__initFields(this)
        BasicGraphicsPipeline__uset_pointBasicArrayList(this, l_points)
    return 0
    return 0
}
func BasicGraphicsPipeline__new_1(p_points int64) int64 {
    BasicGraphicsPipeline__clinit()
    var this int64 = jnew(jcid_BasicGraphicsPipeline, jsize_BasicGraphicsPipeline)
    _ = this
    BasicGraphicsPipeline__init_1(this, p_points)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicGraphicsPipeline__m_setInitMatrix_1__pO(this int64, p_points int64) int64 {
    var l_points int64 = p_points
    _ = l_points
        BasicGraphicsPipeline__uset_pointBasicArrayList(this, l_points)
    return 0
    return 0
}
func BasicGraphicsPipeline__m_createMatrix_0(this int64) int64 {
    return 0
    return 0
}
func BasicGraphicsPipeline__m_translate_2__pII(this int64, p_x int64, p_y int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        var l_newBasicArrayList int64 = BasicArrayListD__new_0()
        _ = l_newBasicArrayList
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_size_0(BasicGraphicsPipeline__uget_pointBasicArrayList(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_pointFactory int64 = PointFactory__s_getInstance_0()
        _ = l_pointFactory
        if (jexc != 0) {
    return 0
    }
        var l_secondPoint int64 = 0
        _ = l_secondPoint
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N67185 bool = true
_ = jfirst_N67185
            for {
                if (!jfirst_N67185) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N67185 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_secondPoint = jr_aget(jgetf_objectArray(BasicGraphicsPipeline__uget_pointBasicArrayList(this)), l_index)
            if (jexc != 0) {
    break
    }
            if jt(jb(jm_getX_0(l_secondPoint) != 1000)) {
                jm_add_1__hU(l_newBasicArrayList, jm_createXY_2__hII(l_pointFactory, ji(jm_getX_0(l_secondPoint) + l_x), ji(jm_getY_0(l_secondPoint) + l_y)))
                if (jexc != 0) {
    break
    }
            } else {
                jm_add_1__hO__xGPoint(l_newBasicArrayList, l_secondPoint)
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        BasicGraphicsPipeline__uset_pointBasicArrayList(this, l_newBasicArrayList)
    return 0
    return 0
}
func BasicGraphicsPipeline__m_rotateToAngle_1__pO(this int64, p_angle int64) int64 {
    var l_angle int64 = p_angle
    _ = l_angle
        jm_rotate_1__hI(this, jm_getValue_0(l_angle))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicGraphicsPipeline__m_rotate_1__pI(this int64, p_angle int64) int64 {
    var l_angle int64 = p_angle
    _ = l_angle
        var l_newBasicArrayList int64 = BasicArrayListD__new_0()
        _ = l_newBasicArrayList
        if (jexc != 0) {
    return 0
    }
        var l_secondPoint int64 = 0
        _ = l_secondPoint
        var l_y int64 = 0
        _ = l_y
        var l_secondX int64 = 0
        _ = l_secondX
        var l_secondY int64 = 0
        _ = l_secondY
        var l_point int64 = 0
        _ = l_point
        var l_pointFactory int64 = PointFactory__s_getInstance_0()
        _ = l_pointFactory
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_size_0(BasicGraphicsPipeline__uget_pointBasicArrayList(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_sin int64 = 0
        _ = l_sin
        var l_cos int64 = 0
        _ = l_cos
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N68031 bool = true
_ = jfirst_N68031
            for {
                if (!jfirst_N68031) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N68031 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_secondPoint = jr_aget(jgetf_objectArray(BasicGraphicsPipeline__uget_pointBasicArrayList(this)), l_index)
            if (jexc != 0) {
    break
    }
            if jt(jb(jm_getX_0(l_secondPoint) != 1000)) {
                l_sin = jm_sin_1__hI(BasicGraphicsPipeline__uget_noDecimalTrigTable(this), l_angle)
                if (jexc != 0) {
    break
    }
                l_cos = jm_cos_1__hI(BasicGraphicsPipeline__uget_noDecimalTrigTable(this), l_angle)
                if (jexc != 0) {
    break
    }
                l_y = jlmul(jm_getY_0(l_secondPoint), l_sin)
                if (jexc != 0) {
    break
    }
                l_secondX = jlsub((jlmul(jm_getX_0(l_secondPoint), l_cos)), l_y)
                if (jexc != 0) {
    break
    }
                l_secondY = jladd((jlmul(jm_getX_0(l_secondPoint), l_sin)), (jlmul(jm_getY_0(l_secondPoint), l_cos)))
                if (jexc != 0) {
    break
    }
                l_point = jm_createXY_2__hII(l_pointFactory, jidiv(ji(l_secondX), 10000), jidiv(ji(l_secondY), 10000))
                if (jexc != 0) {
    break
    }
                jm_add_1__hO__xGPoint(l_newBasicArrayList, l_point)
                if (jexc != 0) {
    break
    }
            } else {
                jm_add_1__hO__xGPoint(l_newBasicArrayList, l_secondPoint)
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        BasicGraphicsPipeline__uset_pointBasicArrayList(this, l_newBasicArrayList)
    return 0
    return 0
}
func BasicGraphicsPipeline__m_mirror_1__pI(this int64, p_width int64) int64 {
    var l_width int64 = p_width
    _ = l_width
        var l_pointFactory int64 = PointFactory__s_getInstance_0()
        _ = l_pointFactory
        if (jexc != 0) {
    return 0
    }
        var l_halfWidth int64 = (jishr(l_width, 1))
        _ = l_halfWidth
        var l_newBasicArrayList int64 = BasicArrayListD__new_0()
        _ = l_newBasicArrayList
        if (jexc != 0) {
    return 0
    }
        var l_secondPoint int64 = 0
        _ = l_secondPoint
        var l_newX int64 = 0
        _ = l_newX
        var l_point int64 = 0
        _ = l_point
        var l_size int64 = jm_size_0(BasicGraphicsPipeline__uget_pointBasicArrayList(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69012 bool = true
_ = jfirst_N69012
            for {
                if (!jfirst_N69012) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69012 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_secondPoint = jr_aget(jgetf_objectArray(BasicGraphicsPipeline__uget_pointBasicArrayList(this)), l_index)
            if (jexc != 0) {
    break
    }
            if jt(jb(jm_getX_0(l_secondPoint) != 1000)) {
                l_newX = 0
                if jt(jb(jm_getX_0(l_secondPoint) > l_halfWidth)) {
                    l_newX = ji(l_halfWidth - (ji(jm_getX_0(l_secondPoint) - l_halfWidth)))
                    if (jexc != 0) {
    break
    }
                } else {
                    l_newX = ji(l_halfWidth + (ji(l_halfWidth - jm_getX_0(l_secondPoint))))
                    if (jexc != 0) {
    break
    }
                }
                l_point = jm_createXY_2__hII(l_pointFactory, l_newX, jm_getY_0(l_secondPoint))
                if (jexc != 0) {
    break
    }
                jm_add_1__hO__xGPoint(l_newBasicArrayList, l_point)
                if (jexc != 0) {
    break
    }
            } else {
                jm_add_1__hO__xGPoint(l_newBasicArrayList, l_secondPoint)
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        BasicGraphicsPipeline__uset_pointBasicArrayList(this, l_newBasicArrayList)
    return 0
    return 0
}
func BasicGraphicsPipeline__m_getMatrix_0(this int64) int64 {
        return BasicGraphicsPipeline__uget_pointBasicArrayList(this)
    return 0
    return 0
}

