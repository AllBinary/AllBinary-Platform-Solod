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

// jclass AllAnimationsEverywhereTileMapPlacementVisitor extends TileMapPlacementVisitor
var AllAnimationsEverywhereTileMapPlacementVisitor__sinit int64 = 0
func AllAnimationsEverywhereTileMapPlacementVisitor__clinit() int64 {
    if (AllAnimationsEverywhereTileMapPlacementVisitor__sinit != 0) {
        return 0
    }
    AllAnimationsEverywhereTileMapPlacementVisitor__sinit = 1
    TileMapPlacementVisitor__clinit()
    return 0
    return 0
}
func AllAnimationsEverywhereTileMapPlacementVisitor__initFields(this int64) int64 {
    return 0
    return 0
}
func AllAnimationsEverywhereTileMapPlacementVisitor__init_0(this int64) int64 {
    TileMapPlacementVisitor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AllAnimationsEverywhereTileMapPlacementVisitor__initFields(this)
    return 0
}
func AllAnimationsEverywhereTileMapPlacementVisitor__new_0() int64 {
    AllAnimationsEverywhereTileMapPlacementVisitor__clinit()
    var this int64 = jnew(jcid_AllAnimationsEverywhereTileMapPlacementVisitor, jsize_AllAnimationsEverywhereTileMapPlacementVisitor)
    _ = this
    AllAnimationsEverywhereTileMapPlacementVisitor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AllAnimationsEverywhereTileMapPlacementVisitor__m_visit_2__pOA(this int64, p_lastMap int64, p_mapData int64) int64 {
    var l_lastMap int64 = p_lastMap
    _ = l_lastMap
    var l_mapData int64 = p_mapData
    _ = l_mapData
        var l_size int64 = jr_alen(l_mapData)
        _ = l_size
        var l_size2 int64 = ji(jr_alen(jr_aget(l_mapData, 0)) - 7)
        _ = l_size2
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N67621 bool = true
_ = jfirst_N67621
            for {
                if (!jfirst_N67621) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N67621 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            {
                var l_index2 int64 = 0
            _ = l_index2
                var jfirst_N67629 bool = true
_ = jfirst_N67629
                for {
                    if (!jfirst_N67629) {
                        l_index2 = ji(l_index2 + 7)
                    }
                    jfirst_N67629 = false
                    if (!jt(jb(l_index2 < l_size2))) {
                        break
                    }
                jr_aset(jr_aget(l_mapData, l_index), l_index2, 1)
                if (jexc != 0) {
    break
    }
                jr_aset(jr_aget(l_mapData, l_index), ji(l_index2 + 1), 17)
                if (jexc != 0) {
    break
    }
                jr_aset(jr_aget(l_mapData, l_index), ji(l_index2 + 2), 33)
                if (jexc != 0) {
    break
    }
                jr_aset(jr_aget(l_mapData, l_index), ji(l_index2 + 3), 49)
                if (jexc != 0) {
    break
    }
                jr_aset(jr_aget(l_mapData, l_index), ji(l_index2 + 4), 65)
                if (jexc != 0) {
    break
    }
                jr_aset(jr_aget(l_mapData, l_index), ji(l_index2 + 5), 81)
                if (jexc != 0) {
    break
    }
                jr_aset(jr_aget(l_mapData, l_index), ji(l_index2 + 6), 97)
                if (jexc != 0) {
    break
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

