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
// jpackage org.allbinary.game.layer

// jclass LayerPlacer extends Object
// jfield LayerPlacer enumerationUtil layerInterfaceVisitor dimension
var LayerPlacer__sinit int64 = 0
func LayerPlacer__clinit() int64 {
    if (LayerPlacer__sinit != 0) {
        return 0
    }
    LayerPlacer__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func LayerPlacer__initFields(this int64) int64 {
    LayerPlacer__uset_enumerationUtil(this, EnumerationUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LayerPlacer__init_2(this int64, p_layerInterfaceVisitor int64, p_dimension int64) int64 {
    var l_layerInterfaceVisitor int64 = p_layerInterfaceVisitor
    _ = l_layerInterfaceVisitor
    var l_dimension int64 = p_dimension
    _ = l_dimension
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    LayerPlacer__initFields(this)
        LayerPlacer__uset_layerInterfaceVisitor(this, l_layerInterfaceVisitor)
        LayerPlacer__uset_dimension(this, l_dimension)
    return 0
    return 0
}
func LayerPlacer__new_2(p_layerInterfaceVisitor int64, p_dimension int64) int64 {
    LayerPlacer__clinit()
    var this int64 = jnew(jcid_LayerPlacer, jsize_LayerPlacer)
    _ = this
    LayerPlacer__init_2(this, p_layerInterfaceVisitor, p_dimension)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LayerPlacer__m_processList_1__pO(this int64, p_list int64) int64 {
    var l_list int64 = p_list
    _ = l_list
        var l_size int64 = jm_size_0(l_list)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_layerPlacementInterface int64 = 0
        _ = l_layerPlacementInterface
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N70008 bool = true
_ = jfirst_N70008
            for {
                if (!jfirst_N70008) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70008 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_layerPlacementInterface = jr_aget(jgetf_objectArray(l_list), l_index)
            if (jexc != 0) {
    break
    }
            jm_process_1__hO__xLayerPlacementInterface(this, l_layerPlacementInterface)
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
func LayerPlacer__m_process_1__pO(this int64, p_layerPlacementInterface int64) int64 {
    var l_layerPlacementInterface int64 = p_layerPlacementInterface
    _ = l_layerPlacementInterface
        var l_relativePoint int64 = jm_getPoint_1__hO__xLayerPlacementInterface(this, l_layerPlacementInterface)
        _ = l_relativePoint
        if (jexc != 0) {
    return 0
    }
        var l_layerInterfaceFactory int64 = LayerInterfaceFactory__s_getInstance_0()
        _ = l_layerInterfaceFactory
        if (jexc != 0) {
    return 0
    }
        var l_hashtable int64 = jm_getInstance_0(l_layerPlacementInterface)
        _ = l_hashtable
        if (jexc != 0) {
    return 0
    }
        var l_enumeration int64 = jm_keys_0(l_hashtable)
        _ = l_enumeration
        if (jexc != 0) {
    return 0
    }
        var l_point int64 = 0
        _ = l_point
        var l_layerHashtable int64 = 0
        _ = l_layerHashtable
        var l_x int64 = 0
        _ = l_x
        var l_y int64 = 0
        _ = l_y
        var l_z int64 = 0
        _ = l_z
        var l_layerInterface int64 = 0
        _ = l_layerInterface
        for jt(jm_hasMoreElements_1__hO__xEnumeration(LayerPlacer__uget_enumerationUtil(this), l_enumeration)) {
            l_point = jm_nextElement_1__hO__xEnumeration(LayerPlacer__uget_enumerationUtil(this), l_enumeration)
            if (jexc != 0) {
    break
    }
            l_layerHashtable = jm_get_1__hO__xGPoint(l_hashtable, l_point)
            if (jexc != 0) {
    break
    }
            l_x = ji(jm_getX_0(l_point) + jm_getX_0(l_relativePoint))
            if (jexc != 0) {
    break
    }
            l_y = ji(jm_getY_0(l_point) + jm_getY_0(l_relativePoint))
            if (jexc != 0) {
    break
    }
            l_z = ji(jm_getZ_0(l_point) + jm_getZ_0(l_relativePoint))
            if (jexc != 0) {
    break
    }
            l_layerInterface = jm_getNexInstance_4__hOIII__xABHashtable_int_int_int(l_layerInterfaceFactory, l_layerHashtable, l_x, l_y, l_z)
            if (jexc != 0) {
    break
    }
            jm_visit_1__hO__xAllBinaryLayer(LayerPlacer__uget_layerInterfaceVisitor(this), l_layerInterface)
            if (jexc != 0) {
    break
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func LayerPlacer__m_getPoint_1__pO(this int64, p_layerPlacementInterface int64) int64 {
    var l_layerPlacementInterface int64 = p_layerPlacementInterface
    _ = l_layerPlacementInterface
        var l_pointFactory int64 = PointFactory__s_getInstance_0()
        _ = l_pointFactory
        if (jexc != 0) {
    return 0
    }
        var l_layerPlacementType int64 = jm_getLayerType_0(l_layerPlacementInterface)
        _ = l_layerPlacementType
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_layerPlacementType == jgetf_MAP(LayerPlacementTypeFactory__s_getInstance_0()))) {
            var l_width int64 = jm_getWidth_0(l_layerPlacementInterface)
            _ = l_width
            if (jexc != 0) {
    return 0
    }
            var l_height int64 = jm_getHeight_0(l_layerPlacementInterface)
            _ = l_height
            if (jexc != 0) {
    return 0
    }
            var l_x int64 = (jidiv((ji(jm_getX_0(LayerPlacer__uget_dimension(this)) - l_width)), 2))
            _ = l_x
            if (jexc != 0) {
    return 0
    }
            var l_y int64 = (jidiv((ji(jm_getY_0(LayerPlacer__uget_dimension(this)) - l_height)), 2))
            _ = l_y
            if (jexc != 0) {
    return 0
    }
            return jm_createXY_2__hII(l_pointFactory, l_x, l_y)
        } else if jt(jb(l_layerPlacementType == jgetf_UP(LayerPlacementTypeFactory__s_getInstance_0()))) {
            var l_width int64 = jm_getWidth_0(l_layerPlacementInterface)
            _ = l_width
            if (jexc != 0) {
    return 0
    }
            var l_height int64 = jm_getHeight_0(l_layerPlacementInterface)
            _ = l_height
            if (jexc != 0) {
    return 0
    }
            var l_x int64 = (jidiv((ji(jm_getX_0(LayerPlacer__uget_dimension(this)) - l_width)), 2))
            _ = l_x
            if (jexc != 0) {
    return 0
    }
            var l_y int64 = ji(0 - l_height)
            _ = l_y
            return jm_createXY_2__hII(l_pointFactory, l_x, l_y)
        } else {
            jthrow(Exception__new_1(jr_literal(&jls_99468899c8b3, "PlacementType Not Recognized")))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
var jls_99468899c8b3 int64 = 0

