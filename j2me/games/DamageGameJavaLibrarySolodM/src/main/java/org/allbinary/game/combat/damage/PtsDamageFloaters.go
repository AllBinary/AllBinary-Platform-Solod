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

// jclass PtsDamageFloaters extends DamageFloaters
// jfield PtsDamageFloaters basicSetColorUtil layerInterface lastDamage lastDamageString lastDamageStringSizeArray circularIndexUtil primitiveLongUtil myRandomFactory
var PtsDamageFloaters__sinit int64 = 0
var PtsDamageFloaters__sv_basicColorArrayIndexer int64 = 0
func PtsDamageFloaters__sget_basicColorArrayIndexer() int64 {
    PtsDamageFloaters__clinit()
    return PtsDamageFloaters__sv_basicColorArrayIndexer
    return 0
}
func PtsDamageFloaters__sset_basicColorArrayIndexer(v int64) int64 {
    PtsDamageFloaters__clinit()
    PtsDamageFloaters__sv_basicColorArrayIndexer = v
    return v
    return 0
}
func PtsDamageFloaters__clinit() int64 {
    if (PtsDamageFloaters__sinit != 0) {
        return 0
    }
    PtsDamageFloaters__sinit = 1
    DamageFloaters__clinit()
    PtsDamageFloaters__sv_basicColorArrayIndexer = BasicColorArrayIndexer__new_1(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(4), 0, jgetf_WHITE(BasicColorFactory__s_getInstance_0())), 1, jgetf_RED(BasicColorFactory__s_getInstance_0())), 2, jgetf_YELLOW(BasicColorFactory__s_getInstance_0())), 3, jgetf_BLUE(BasicColorFactory__s_getInstance_0())))
    return 0
    return 0
}
func PtsDamageFloaters__initFields(this int64) int64 {
    PtsDamageFloaters__uset_basicSetColorUtil(this, BasicColorSetUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    PtsDamageFloaters__uset_lastDamage(this, jr_newArray(5))
    if (jexc != 0) {
        return 0
    }
    PtsDamageFloaters__uset_lastDamageString(this, jr_newArray2(5, 0))
    if (jexc != 0) {
        return 0
    }
    PtsDamageFloaters__uset_lastDamageStringSizeArray(this, jr_newArray(5))
    if (jexc != 0) {
        return 0
    }
    PtsDamageFloaters__uset_circularIndexUtil(this, CircularIndexUtil__s_createInstance_1__hI(5))
    if (jexc != 0) {
        return 0
    }
    PtsDamageFloaters__uset_myRandomFactory(this, MyRandomFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PtsDamageFloaters__init_1(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    DamageFloaters__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PtsDamageFloaters__initFields(this)
        PtsDamageFloaters__uset_primitiveLongUtil(this, PrimitiveLongUtil__s_createPowerOfTen_1__hI(100000))
        if (jexc != 0) {
    return 0
    }
        PtsDamageFloaters__uset_layerInterface(this, l_layerInterface)
        var l_CHAR_ARRAY int64 = jm_getZeroCharArray_0(CharArrayFactory__s_getInstance_0())
        _ = l_CHAR_ARRAY
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jr_alen(PtsDamageFloaters__uget_lastDamageString(this)) - 1)
        _ = l_index
            var jfirst_N70671 bool = true
_ = jfirst_N70671
            for {
                if (!jfirst_N70671) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N70671 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            jr_aset(PtsDamageFloaters__uget_lastDamageString(this), l_index, l_CHAR_ARRAY)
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
func PtsDamageFloaters__new_1(p_layerInterface int64) int64 {
    PtsDamageFloaters__clinit()
    var this int64 = jnew(jcid_PtsDamageFloaters, jsize_PtsDamageFloaters)
    _ = this
    PtsDamageFloaters__init_1(this, p_layerInterface)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PtsDamageFloaters__m_add_1__pI(this int64, p_damage int64) int64 {
    var l_damage int64 = p_damage
    _ = l_damage
        var l_index int64 = jm_getIndex_0(PtsDamageFloaters__uget_circularIndexUtil(this))
        _ = l_index
        if (jexc != 0) {
    return 0
    }
        jr_aset(PtsDamageFloaters__uget_lastDamage(this), l_index, l_damage)
        if (jexc != 0) {
    return 0
    }
        jr_aset(PtsDamageFloaters__uget_lastDamageString(this), l_index, jm_getCharArray_1__hI(PtsDamageFloaters__uget_primitiveLongUtil(this), jr_aget(PtsDamageFloaters__uget_lastDamage(this), l_index)))
        if (jexc != 0) {
    return 0
    }
        jr_aset(PtsDamageFloaters__uget_lastDamageStringSizeArray(this), l_index, jm_getCurrentTotalDigits_0(PtsDamageFloaters__uget_primitiveLongUtil(this)))
        if (jexc != 0) {
    return 0
    }
        jm_next_0(PtsDamageFloaters__uget_circularIndexUtil(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PtsDamageFloaters__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        var l_viewPosition int64 = jm_getViewPosition_0(PtsDamageFloaters__uget_layerInterface(this))
        _ = l_viewPosition
        if (jexc != 0) {
    return 0
    }
        var l_x int64 = jm_getX_0(l_viewPosition)
        _ = l_x
        if (jexc != 0) {
    return 0
    }
        var l_y int64 = jm_getY_0(l_viewPosition)
        _ = l_y
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jr_alen(PtsDamageFloaters__uget_lastDamage(this)) - 1)
        _ = l_index
            var jfirst_N71331 bool = true
_ = jfirst_N71331
            for {
                if (!jfirst_N71331) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N71331 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            if jt(jb(jr_aget(PtsDamageFloaters__uget_lastDamage(this), l_index) != 0)) {
                var l_delta int64 = ji(10 * (ji(l_index + 2)))
                _ = l_delta
                jm_setBasicColorP_2__hOU(PtsDamageFloaters__uget_basicSetColorUtil(this), l_graphics, jm_get_0(PtsDamageFloaters__sget_basicColorArrayIndexer()))
                if (jexc != 0) {
    break
    }
                jm_drawChars_6__hAIIIII(l_graphics, jr_aget(PtsDamageFloaters__uget_lastDamageString(this), l_index), 0, jr_aget(PtsDamageFloaters__uget_lastDamageStringSizeArray(this), l_index), ji(l_x - jm_getNextInt_1__hI(PtsDamageFloaters__uget_myRandomFactory(this), l_delta)), ji(l_y - l_delta), 0)
                if (jexc != 0) {
    break
    }
                jm_next_0(PtsDamageFloaters__sget_basicColorArrayIndexer())
                if (jexc != 0) {
    break
    }
            }
            jr_aset(PtsDamageFloaters__uget_lastDamage(this), l_index, 0)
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

