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
// jpackage org.allbinary.game.layer.weapon

// jclass WeaponLayerArrayLayerCircularStaticPool extends Object
// jfield WeaponLayerArrayLayerCircularStaticPool MAX circularIndexUtil WEAPONLAYER_ARRAY TWO_WEAPONLAYER_ARRAY THREE_WEAPONLAYER_ARRAY
var WeaponLayerArrayLayerCircularStaticPool__sinit int64 = 0
var WeaponLayerArrayLayerCircularStaticPool__sv_instance int64 = 0
func WeaponLayerArrayLayerCircularStaticPool__sget_instance() int64 {
    WeaponLayerArrayLayerCircularStaticPool__clinit()
    return WeaponLayerArrayLayerCircularStaticPool__sv_instance
    return 0
}
func WeaponLayerArrayLayerCircularStaticPool__sset_instance(v int64) int64 {
    WeaponLayerArrayLayerCircularStaticPool__clinit()
    WeaponLayerArrayLayerCircularStaticPool__sv_instance = v
    return v
    return 0
}
func WeaponLayerArrayLayerCircularStaticPool__clinit() int64 {
    if (WeaponLayerArrayLayerCircularStaticPool__sinit != 0) {
        return 0
    }
    WeaponLayerArrayLayerCircularStaticPool__sinit = 1
    Object__clinit()
    WeaponLayerArrayLayerCircularStaticPool__sv_instance = WeaponLayerArrayLayerCircularStaticPool__new_0()
    return 0
    return 0
}
func WeaponLayerArrayLayerCircularStaticPool__initFields(this int64) int64 {
    WeaponLayerArrayLayerCircularStaticPool__uset_MAX(this, 5)
    if (jexc != 0) {
        return 0
    }
    WeaponLayerArrayLayerCircularStaticPool__uset_circularIndexUtil(this, CircularIndexUtil__s_createInstance_1__hI(WeaponLayerArrayLayerCircularStaticPool__uget_MAX(this)))
    if (jexc != 0) {
        return 0
    }
    WeaponLayerArrayLayerCircularStaticPool__uset_WEAPONLAYER_ARRAY(this, jr_newArray(ji(WeaponLayerArrayLayerCircularStaticPool__uget_MAX(this) * 2)))
    if (jexc != 0) {
        return 0
    }
    WeaponLayerArrayLayerCircularStaticPool__uset_TWO_WEAPONLAYER_ARRAY(this, jr_newArray(WeaponLayerArrayLayerCircularStaticPool__uget_MAX(this)))
    if (jexc != 0) {
        return 0
    }
    WeaponLayerArrayLayerCircularStaticPool__uset_THREE_WEAPONLAYER_ARRAY(this, jr_newArray(WeaponLayerArrayLayerCircularStaticPool__uget_MAX(this)))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func WeaponLayerArrayLayerCircularStaticPool__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return WeaponLayerArrayLayerCircularStaticPool__initFields(this)
    return 0
}
func WeaponLayerArrayLayerCircularStaticPool__new_0() int64 {
    WeaponLayerArrayLayerCircularStaticPool__clinit()
    var this int64 = jnew(jcid_WeaponLayerArrayLayerCircularStaticPool, jsize_WeaponLayerArrayLayerCircularStaticPool)
    _ = this
    WeaponLayerArrayLayerCircularStaticPool__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func WeaponLayerArrayLayerCircularStaticPool__s_getInstance_0() int64 {
    WeaponLayerArrayLayerCircularStaticPool__clinit()
        return WeaponLayerArrayLayerCircularStaticPool__sget_instance()
    return 0
    return 0
}
func WeaponLayerArrayLayerCircularStaticPool__m_init_0(this int64) int64 {
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N72117 bool = true
_ = jfirst_N72117
            for {
                if (!jfirst_N72117) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N72117 = false
                if (!jt(jb(l_index < WeaponLayerArrayLayerCircularStaticPool__uget_MAX(this)))) {
                    break
                }
            jr_aset(WeaponLayerArrayLayerCircularStaticPool__uget_WEAPONLAYER_ARRAY(this), l_index, jr_newArray(1))
            if (jexc != 0) {
    break
    }
            jr_aset(WeaponLayerArrayLayerCircularStaticPool__uget_TWO_WEAPONLAYER_ARRAY(this), l_index, jr_newArray(2))
            if (jexc != 0) {
    break
    }
            jr_aset(WeaponLayerArrayLayerCircularStaticPool__uget_THREE_WEAPONLAYER_ARRAY(this), l_index, jr_newArray(3))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        WeaponLayerArrayLayerCircularStaticPool__uset_WEAPONLAYER_ARRAY(this, WeaponLayerArrayLayerCircularStaticPool__uget_WEAPONLAYER_ARRAY(this))
        WeaponLayerArrayLayerCircularStaticPool__uset_TWO_WEAPONLAYER_ARRAY(this, WeaponLayerArrayLayerCircularStaticPool__uget_TWO_WEAPONLAYER_ARRAY(this))
        WeaponLayerArrayLayerCircularStaticPool__uset_THREE_WEAPONLAYER_ARRAY(this, WeaponLayerArrayLayerCircularStaticPool__uget_THREE_WEAPONLAYER_ARRAY(this))
    return 0
    return 0
}
func WeaponLayerArrayLayerCircularStaticPool__m_getWeaponLayerArrays_1__pI(this int64, p_size int64) int64 {
    var l_size int64 = p_size
    _ = l_size
        if jt(jb(l_size == 1)) {
            return WeaponLayerArrayLayerCircularStaticPool__uget_WEAPONLAYER_ARRAY(this)
        } else if jt(jb(l_size == 2)) {
            return WeaponLayerArrayLayerCircularStaticPool__uget_TWO_WEAPONLAYER_ARRAY(this)
        } else if jt(jb(l_size == 3)) {
            return WeaponLayerArrayLayerCircularStaticPool__uget_THREE_WEAPONLAYER_ARRAY(this)
        }
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WeaponLayerArrayLayerCircularStaticPool__m_getInstanceArray_1__pI(this int64, p_size int64) int64 {
    var l_size int64 = p_size
    _ = l_size
        var l_weaponLayerArray int64 = jr_aget(jm_getWeaponLayerArrays_1__hI(this, l_size), jm_getIndex_0(WeaponLayerArrayLayerCircularStaticPool__uget_circularIndexUtil(this)))
        _ = l_weaponLayerArray
        if (jexc != 0) {
    return 0
    }
        jm_next_0(WeaponLayerArrayLayerCircularStaticPool__uget_circularIndexUtil(this))
        if (jexc != 0) {
    return 0
    }
        return l_weaponLayerArray
    return 0
    return 0
}

