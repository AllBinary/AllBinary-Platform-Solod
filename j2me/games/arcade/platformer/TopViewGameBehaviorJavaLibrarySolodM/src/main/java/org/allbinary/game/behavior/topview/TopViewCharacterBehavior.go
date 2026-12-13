// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.game.behavior.topview

// jclass TopViewCharacterBehavior extends Object
var TopViewCharacterBehavior__sinit int64 = 0
func TopViewCharacterBehavior__clinit() int64 {
    if (TopViewCharacterBehavior__sinit != 0) {
        return 0
    }
    TopViewCharacterBehavior__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func TopViewCharacterBehavior__initFields(this int64) int64 {
    return 0
    return 0
}
func TopViewCharacterBehavior__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return TopViewCharacterBehavior__initFields(this)
    return 0
}
func TopViewCharacterBehavior__new_0() int64 {
    TopViewCharacterBehavior__clinit()
    var this int64 = jnew(jcid_TopViewCharacterBehavior, jsize_TopViewCharacterBehavior)
    _ = this
    TopViewCharacterBehavior__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TopViewCharacterBehavior__m_terrainEvent_6__pOOIIAO(this int64, p_layer int64, p_direction int64, p_x int64, p_y int64, p_geographicMapInterfaceArray int64, p_geographicMapCellPosition int64) int64 {
    var l_layer int64 = p_layer
    _ = l_layer
    var l_direction int64 = p_direction
    _ = l_direction
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
    return 0
    return 0
}
func TopViewCharacterBehavior__m_terrainMove_4__pOAII(this int64, p_layer int64, p_geographicMapInterfaceArray int64, p_x int64, p_y int64) int64 {
    var l_layer int64 = p_layer
    _ = l_layer
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    return 0
    return 0
}
func TopViewCharacterBehavior__m_hasSolidBlock_2__pAA(this int64, p_geographicMapInterfaceArray int64, p_geographicMapCellTypeArray int64) int64 {
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
    var l_geographicMapCellTypeArray int64 = p_geographicMapCellTypeArray
    _ = l_geographicMapCellTypeArray
        var l_size int64 = jr_alen(l_geographicMapInterfaceArray)
        _ = l_size
        var l_basicTopViewGeographicMapCellTypeFactory int64 = 0
        _ = l_basicTopViewGeographicMapCellTypeFactory
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N70390 bool = true
_ = jfirst_N70390
            for {
                if (!jfirst_N70390) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70390 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_basicTopViewGeographicMapCellTypeFactory = jm_getGeographicMapCellTypeFactory_0(jr_aget(l_geographicMapInterfaceArray, l_index))
            if (jexc != 0) {
    break
    }
            if jt(jm_isType_1__hO(jgetf_BLOCK_CELL_TYPE(l_basicTopViewGeographicMapCellTypeFactory), jr_aget(l_geographicMapCellTypeArray, l_index))) {
                return 1
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return 0
    return 0
    return 0
}

