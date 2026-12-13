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
// jpackage org.allbinary.layer

// jclass LayerInterfaceFactory extends Object
// jfield LayerInterfaceFactory logUtil list HASHTABLE_LABEL
var LayerInterfaceFactory__sinit int64 = 0
var LayerInterfaceFactory__sv_SINGLETON int64 = 0
func LayerInterfaceFactory__sget_SINGLETON() int64 {
    LayerInterfaceFactory__clinit()
    return LayerInterfaceFactory__sv_SINGLETON
    return 0
}
func LayerInterfaceFactory__sset_SINGLETON(v int64) int64 {
    LayerInterfaceFactory__clinit()
    LayerInterfaceFactory__sv_SINGLETON = v
    return v
    return 0
}
func LayerInterfaceFactory__clinit() int64 {
    if (LayerInterfaceFactory__sinit != 0) {
        return 0
    }
    LayerInterfaceFactory__sinit = 1
    Object__clinit()
    LayerInterfaceFactory__sv_SINGLETON = LayerInterfaceFactory__new_0()
    return 0
    return 0
}
func LayerInterfaceFactory__initFields(this int64) int64 {
    LayerInterfaceFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    LayerInterfaceFactory__uset_list(this, jm_getImmutableInstance_0(BasicArrayListUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    LayerInterfaceFactory__uset_HASHTABLE_LABEL(this, jr_literal(&jls_b496a295e407, "Hashtable: "))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LayerInterfaceFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return LayerInterfaceFactory__initFields(this)
    return 0
}
func LayerInterfaceFactory__new_0() int64 {
    LayerInterfaceFactory__clinit()
    var this int64 = jnew(jcid_LayerInterfaceFactory, jsize_LayerInterfaceFactory)
    _ = this
    LayerInterfaceFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LayerInterfaceFactory__s_getInstance_0() int64 {
    LayerInterfaceFactory__clinit()
        return LayerInterfaceFactory__sget_SINGLETON()
    return 0
    return 0
}
func LayerInterfaceFactory__m_init_0(this int64) int64 {
        LayerInterfaceFactory__uset_list(this, BasicArrayListD__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func LayerInterfaceFactory__m_getNexInstance_4__pOIII(this int64, p_hashtable int64, p_x int64, p_y int64, p_z int64) int64 {
    var l_hashtable int64 = p_hashtable
    _ = l_hashtable
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_z int64 = p_z
    _ = l_z
        var l_commonStrings int64 = CommonStrings__s_getInstance_0()
        _ = l_commonStrings
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(LayerInterfaceFactory__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), LayerInterfaceFactory__uget_HASHTABLE_LABEL(this)), jm_toString_1__hO__xABHashtable(StringUtil__s_getInstance_0(), l_hashtable))), this, jgetf_GET_INSTANCE(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        var l_typeInteger int64 = jm_get_1__hO__xAny(l_hashtable, Layer__sget_ID())
        _ = l_typeInteger
        if (jexc != 0) {
    return 0
    }
        var l_layerInterfaceFactoryInterface int64 = jr_aget(jgetf_objectArray(LayerInterfaceFactory__uget_list(this)), ji(jm_intValue_0(l_typeInteger) - 1))
        _ = l_layerInterfaceFactoryInterface
        if (jexc != 0) {
    return 0
    }
        return jm_getNextInstance_4__hOIII__xABHashtable_int_int_int(l_layerInterfaceFactoryInterface, l_hashtable, l_x, l_y, l_z)
    return 0
    return 0
}
func LayerInterfaceFactory__m_add_1__pO(this int64, p_layerInterfaceFactoryInterface int64) int64 {
    var l_layerInterfaceFactoryInterface int64 = p_layerInterfaceFactoryInterface
    _ = l_layerInterfaceFactoryInterface
        jm_add_1__hO__xLayerInterfaceFactoryInterface(LayerInterfaceFactory__uget_list(this), l_layerInterfaceFactoryInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_b496a295e407 int64 = 0

