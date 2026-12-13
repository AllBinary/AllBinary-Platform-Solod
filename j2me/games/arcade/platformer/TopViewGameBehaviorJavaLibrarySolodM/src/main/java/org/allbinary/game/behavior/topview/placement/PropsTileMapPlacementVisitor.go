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
// jpackage org.allbinary.game.behavior.topview.placement

// jclass PropsTileMapPlacementVisitor extends TileMapPlacementVisitor
// jfield PropsTileMapPlacementVisitor logUtil randomFactory
var PropsTileMapPlacementVisitor__sinit int64 = 0
func PropsTileMapPlacementVisitor__clinit() int64 {
    if (PropsTileMapPlacementVisitor__sinit != 0) {
        return 0
    }
    PropsTileMapPlacementVisitor__sinit = 1
    TileMapPlacementVisitor__clinit()
    return 0
    return 0
}
func PropsTileMapPlacementVisitor__initFields(this int64) int64 {
    PropsTileMapPlacementVisitor__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    PropsTileMapPlacementVisitor__uset_randomFactory(this, MyRandomFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PropsTileMapPlacementVisitor__init_0(this int64) int64 {
    TileMapPlacementVisitor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PropsTileMapPlacementVisitor__initFields(this)
    return 0
}
func PropsTileMapPlacementVisitor__new_0() int64 {
    PropsTileMapPlacementVisitor__clinit()
    var this int64 = jnew(jcid_PropsTileMapPlacementVisitor, jsize_PropsTileMapPlacementVisitor)
    _ = this
    PropsTileMapPlacementVisitor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PropsTileMapPlacementVisitor__m_visit_2__pOA(this int64, p_lastMap int64, p_mapData int64) int64 {
    var l_lastMap int64 = p_lastMap
    _ = l_lastMap
    var l_mapData int64 = p_mapData
    _ = l_mapData
        var l_layerIndex int64 = 0
        _ = l_layerIndex
        var l_tileLayer int64 = (jm_getLayer_1__hI(l_lastMap, l_layerIndex))
        _ = l_tileLayer
        if (jexc != 0) {
    return 0
    }
        var l_mapArray int64 = jm_getMapArray_0(l_tileLayer)
        _ = l_mapArray
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_mapData)
        _ = l_size
        var l_size2 int64 = jr_alen(jr_aget(l_mapData, 0))
        _ = l_size2
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N70367 bool = true
_ = jfirst_N70367
            for {
                if (!jfirst_N70367) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70367 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            {
                var l_index2 int64 = 0
            _ = l_index2
                var jfirst_N70375 bool = true
_ = jfirst_N70375
                for {
                    if (!jfirst_N70375) {
                        l_index2 = ji(l_index2 + 1)
                    }
                    jfirst_N70375 = false
                    if (!jt(jb(l_index2 < l_size2))) {
                        break
                    }
                if jt(jb(jr_aget(jr_aget(l_mapArray, l_index), l_index2) == 14)) {
                } else {
                    jm_visit2_4__hAAII(this, l_mapArray, l_mapData, l_index, l_index2)
                    if (jexc != 0) {
    break
    }
                }
                if jt(jb(jirem(l_index, 7) == 0)) {
                    if jt(jb(jr_aget(jr_aget(l_mapArray, l_index), l_index2) == 19)) {
                        var l_randomInt int64 = jm_getAbsoluteNextIntAllowZero_1__hI(PropsTileMapPlacementVisitor__uget_randomFactory(this), 3)
                        _ = l_randomInt
                        if (jexc != 0) {
    break
    }
                        if jt(jb(l_randomInt == 0)) {
                            jr_aset(jr_aget(l_mapData, l_index), l_index2, 1)
                            if (jexc != 0) {
    break
    }
                        } else if jt(jb(l_randomInt == 1)) {
                            jr_aset(jr_aget(l_mapData, l_index), l_index2, 81)
                            if (jexc != 0) {
    break
    }
                        } else if jt(jb(l_randomInt == 2)) {
                            jr_aset(jr_aget(l_mapData, l_index), l_index2, 97)
                            if (jexc != 0) {
    break
    }
                        }
                    } else if jt(jb(jr_aget(jr_aget(l_mapArray, l_index), l_index2) == 17)) {
                        var l_randomInt int64 = jm_getAbsoluteNextIntAllowZero_1__hI(PropsTileMapPlacementVisitor__uget_randomFactory(this), 3)
                        _ = l_randomInt
                        if (jexc != 0) {
    break
    }
                        if jt(jb(l_randomInt == 0)) {
                            jr_aset(jr_aget(l_mapData, l_index), l_index2, 17)
                            if (jexc != 0) {
    break
    }
                        } else if jt(jb(l_randomInt == 1)) {
                            jr_aset(jr_aget(l_mapData, l_index), l_index2, 81)
                            if (jexc != 0) {
    break
    }
                        } else if jt(jb(l_randomInt == 2)) {
                            jr_aset(jr_aget(l_mapData, l_index), l_index2, 97)
                            if (jexc != 0) {
    break
    }
                        }
                    }
                }
                if jt(jb(jirem(l_index2, 7) == 0)) {
                    if jt(jb(jr_aget(jr_aget(l_mapArray, l_index), l_index2) == 34)) {
                        var l_randomInt int64 = jm_getAbsoluteNextIntAllowZero_1__hI(PropsTileMapPlacementVisitor__uget_randomFactory(this), 4)
                        _ = l_randomInt
                        if (jexc != 0) {
    break
    }
                        if jt(jb(l_randomInt == 0)) {
                            jr_aset(jr_aget(l_mapData, l_index), l_index2, 33)
                            if (jexc != 0) {
    break
    }
                        } else if jt(jb(l_randomInt == 1)) {
                            jr_aset(jr_aget(l_mapData, l_index), l_index2, 65)
                            if (jexc != 0) {
    break
    }
                        } else if jt(jb(l_randomInt == 2)) {
                            jr_aset(jr_aget(l_mapData, l_index), l_index2, 81)
                            if (jexc != 0) {
    break
    }
                        } else if jt(jb(l_randomInt == 3)) {
                            jr_aset(jr_aget(l_mapData, l_index), l_index2, 97)
                            if (jexc != 0) {
    break
    }
                        }
                    }
                }
                }
            }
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
func PropsTileMapPlacementVisitor__m_visit2_4__pAAII(this int64, p_mapArray int64, p_mapData int64, p_index int64, p_index2 int64) int64 {
    var l_mapArray int64 = p_mapArray
    _ = l_mapArray
    var l_mapData int64 = p_mapData
    _ = l_mapData
    var l_index int64 = p_index
    _ = l_index
    var l_index2 int64 = p_index2
    _ = l_index2
        var l_commonStrings int64 = CommonStrings__s_getInstance_0()
        _ = l_commonStrings
        if (jexc != 0) {
    return 0
    }
        var l_countX int64 = 0
        _ = l_countX
        var l_countY int64 = 0
        _ = l_countY
        var l_index3 int64 = ji(l_index - 1)
        _ = l_index3
        {
            var l_index4 int64 = ji(l_index2 - 1)
        _ = l_index4
            var jfirst_N71989 bool = true
_ = jfirst_N71989
            for {
                if (!jfirst_N71989) {
                    l_index4 = ji(l_index4 - 1)
                }
                jfirst_N71989 = false
                if (!jt(jb(l_index4 > 0))) {
                    break
                }
            l_index3 = ji(l_index3 - 1)
            if jt(jb(jt(jb(l_index3 < 0)) || jt(jb(l_index4 < 0)))) {
                return 0
            }
            if jt(jb(jt(jb(jr_aget(jr_aget(l_mapArray, l_index3), l_index4) != 14)) || jt(jb(jr_aget(jr_aget(l_mapData, l_index3), l_index4) != 0)))) {
                if jt(jb(jt(jb(l_countX > 10)) && jt(jb(l_countY > 10)))) {
                    {
                        var l_index5 int64 = ji(l_index3 + 1)
                    _ = l_index5
                        var jfirst_N72209 bool = true
_ = jfirst_N72209
                        for {
                            if (!jfirst_N72209) {
                                l_index5 = ji(l_index5 + 1)
                            }
                            jfirst_N72209 = false
                            if (!jt(jb(l_index5 < ji(l_index - 1)))) {
                                break
                            }
                        {
                            var l_index6 int64 = ji(l_index4 + 1)
                        _ = l_index6
                            var jfirst_N72217 bool = true
_ = jfirst_N72217
                            for {
                                if (!jfirst_N72217) {
                                    l_index6 = ji(l_index6 + 1)
                                }
                                jfirst_N72217 = false
                                if (!jt(jb(l_index6 < ji(l_index2 - 1)))) {
                                    break
                                }
                            if jt(jb(jt(jb(jr_aget(jr_aget(l_mapArray, l_index5), l_index6) != 14)) || jt(jb(jr_aget(jr_aget(l_mapData, l_index5), l_index6) != 0)))) {
                                return 0
                            }
                            }
                        }
                        if (jexc != 0) {
    break
    }
                        }
                    }
                    if (jexc != 0) {
    break
    }
                    var l_x int64 = ji(l_index - (jidiv(l_countX, 2)))
                    _ = l_x
                    var l_y int64 = ji(l_index2 - (jidiv(l_countY, 2)))
                    _ = l_y
                    if jt(jb(jt(jb(jt(jb(jt(jb(l_x >= 0)) && jt(jb(l_y >= 0)))) && jt(jb(l_x < jr_alen(l_mapData))))) && jt(jb(l_y < jr_alen(jr_aget(l_mapData, 0)))))) {
                    }
                }
                return 0
            }
            l_countY = ji(l_countY + 1)
            l_countX = ji(l_countX + 1)
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

