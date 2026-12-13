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
// jpackage org.allbinary.game.combat.damage

// jclass AnimationDamageFloaters extends DamageFloaters
// jfield AnimationDamageFloaters logUtil layerInterface animationInterfaceArray circularIndexUtil dx dy
var AnimationDamageFloaters__sinit int64 = 0
func AnimationDamageFloaters__clinit() int64 {
    if (AnimationDamageFloaters__sinit != 0) {
        return 0
    }
    AnimationDamageFloaters__sinit = 1
    DamageFloaters__clinit()
    return 0
    return 0
}
func AnimationDamageFloaters__initFields(this int64) int64 {
    AnimationDamageFloaters__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AnimationDamageFloaters__init_4(this int64, p_layerInterface int64, p_animationInterfaceArray int64, p_dx int64, p_dy int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_animationInterfaceArray int64 = p_animationInterfaceArray
    _ = l_animationInterfaceArray
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
    DamageFloaters__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AnimationDamageFloaters__initFields(this)
        AnimationDamageFloaters__uset_animationInterfaceArray(this, l_animationInterfaceArray)
        {
            var l_index int64 = ji(jr_alen(AnimationDamageFloaters__uget_animationInterfaceArray(this)) - 1)
        _ = l_index
            var jfirst_N71420 bool = true
_ = jfirst_N71420
            for {
                if (!jfirst_N71420) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N71420 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            jm_setFrame_1__hI(jr_aget(AnimationDamageFloaters__uget_animationInterfaceArray(this), l_index), ji(jm_getSize_0(jr_aget(AnimationDamageFloaters__uget_animationInterfaceArray(this), l_index)) - 1))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        AnimationDamageFloaters__uset_layerInterface(this, l_layerInterface)
        AnimationDamageFloaters__uset_circularIndexUtil(this, CircularIndexUtil__s_createInstance_1__hI(jr_alen(AnimationDamageFloaters__uget_animationInterfaceArray(this))))
        if (jexc != 0) {
    return 0
    }
        AnimationDamageFloaters__uset_dx(this, l_dx)
        AnimationDamageFloaters__uset_dy(this, l_dy)
    return 0
    return 0
}
func AnimationDamageFloaters__new_4(p_layerInterface int64, p_animationInterfaceArray int64, p_dx int64, p_dy int64) int64 {
    AnimationDamageFloaters__clinit()
    var this int64 = jnew(jcid_AnimationDamageFloaters, jsize_AnimationDamageFloaters)
    _ = this
    AnimationDamageFloaters__init_4(this, p_layerInterface, p_animationInterfaceArray, p_dx, p_dy)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AnimationDamageFloaters__m_add_1__pI(this int64, p_damage int64) int64 {
    var l_damage int64 = p_damage
    _ = l_damage
        var l_i int64 = jm_getIndex_0(AnimationDamageFloaters__uget_circularIndexUtil(this))
        _ = l_i
        if (jexc != 0) {
    return 0
    }
        jm_setFrame_1__hI(jr_aget(AnimationDamageFloaters__uget_animationInterfaceArray(this), l_i), 0)
        if (jexc != 0) {
    return 0
    }
        jm_next_0(AnimationDamageFloaters__uget_circularIndexUtil(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AnimationDamageFloaters__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        for {
            var l_viewPosition int64 = jm_getViewPosition_0(AnimationDamageFloaters__uget_layerInterface(this))
            _ = l_viewPosition
            if (jexc != 0) {
    break
    }
            var l_x int64 = jm_getX_0(l_viewPosition)
            _ = l_x
            if (jexc != 0) {
    break
    }
            var l_y int64 = jm_getY_0(l_viewPosition)
            _ = l_y
            if (jexc != 0) {
    break
    }
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N72148 bool = true
_ = jfirst_N72148
                for {
                    if (!jfirst_N72148) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N72148 = false
                    if (!jt(jb(l_index < jr_alen(AnimationDamageFloaters__uget_animationInterfaceArray(this))))) {
                        break
                    }
                var l_animationInterface int64 = jr_aget(AnimationDamageFloaters__uget_animationInterfaceArray(this), l_index)
                _ = l_animationInterface
                if (jexc != 0) {
    break
    }
                if jt(jb(jm_getFrame_0(l_animationInterface) < ji(jm_getAnimationSize_0(l_animationInterface) - 1))) {
                    var l_delta int64 = ji(jm_getFrame_0(l_animationInterface) * 20)
                    _ = l_delta
                    if (jexc != 0) {
    break
    }
                    jm_paintXY_3__hOII__xGraphics_int_int(l_animationInterface, l_graphics, ji(l_x + AnimationDamageFloaters__uget_dx(this)), ji(ji(l_y - l_delta) + AnimationDamageFloaters__uget_dy(this)))
                    if (jexc != 0) {
    break
    }
                    jm_nextFrame_0(l_animationInterface)
                    if (jexc != 0) {
    break
    }
                }
                }
            }
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            var l_canvasStrings int64 = CanvasStrings__s_getInstance_0()
            _ = l_canvasStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(AnimationDamageFloaters__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_PAINT(l_canvasStrings), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

