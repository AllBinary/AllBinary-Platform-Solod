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

// jclass AllBinaryGameLayerManager extends AllBinaryLayerManager
// jfield AllBinaryGameLayerManager backgroundBasicColor foregroundBasicColor gameInfo playerGameInputCompositeInterface
var AllBinaryGameLayerManager__sinit int64 = 0
var AllBinaryGameLayerManager__sv_NULL_ALLBINARY_LAYER_MANAGER int64 = 0
func AllBinaryGameLayerManager__sget_NULL_ALLBINARY_LAYER_MANAGER() int64 {
    AllBinaryGameLayerManager__clinit()
    return AllBinaryGameLayerManager__sv_NULL_ALLBINARY_LAYER_MANAGER
    return 0
}
func AllBinaryGameLayerManager__sset_NULL_ALLBINARY_LAYER_MANAGER(v int64) int64 {
    AllBinaryGameLayerManager__clinit()
    AllBinaryGameLayerManager__sv_NULL_ALLBINARY_LAYER_MANAGER = v
    return v
    return 0
}
var AllBinaryGameLayerManager__sv_ID int64 = 0
func AllBinaryGameLayerManager__sget_ID() int64 {
    AllBinaryGameLayerManager__clinit()
    return AllBinaryGameLayerManager__sv_ID
    return 0
}
func AllBinaryGameLayerManager__sset_ID(v int64) int64 {
    AllBinaryGameLayerManager__clinit()
    AllBinaryGameLayerManager__sv_ID = v
    return v
    return 0
}
func AllBinaryGameLayerManager__clinit() int64 {
    if (AllBinaryGameLayerManager__sinit != 0) {
        return 0
    }
    AllBinaryGameLayerManager__sinit = 1
    AllBinaryLayerManager__clinit()
    AllBinaryGameLayerManager__sv_NULL_ALLBINARY_LAYER_MANAGER = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    AllBinaryGameLayerManager__sv_ID = jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 22)
    return 0
    return 0
}
func AllBinaryGameLayerManager__initFields(this int64) int64 {
    AllBinaryGameLayerManager__uset_playerGameInputCompositeInterface(this, NullPlayerGameInputComposite__sget_NULL_PLAYER_GAME_INPUT_COMPOSITE())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AllBinaryGameLayerManager__s_getNullInstance_0() int64 {
    AllBinaryGameLayerManager__clinit()
        if jt(jb(AllBinaryGameLayerManager__sget_NULL_ALLBINARY_LAYER_MANAGER() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            AllBinaryGameLayerManager__sset_NULL_ALLBINARY_LAYER_MANAGER(AllBinaryGameLayerManager__new_3(jgetf_BLACK(BasicColorFactory__s_getInstance_0()), jgetf_WHITE(BasicColorFactory__s_getInstance_0()), GameInfo__sget_NONE()))
            if (jexc != 0) {
    return 0
    }
        }
        return AllBinaryGameLayerManager__sget_NULL_ALLBINARY_LAYER_MANAGER()
    return 0
    return 0
}
func AllBinaryGameLayerManager__init_3(this int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64, p_gameInfo int64) int64 {
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
    var l_gameInfo int64 = p_gameInfo
    _ = l_gameInfo
    AllBinaryLayerManager__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AllBinaryGameLayerManager__initFields(this)
        AllBinaryGameLayerManager__uset_backgroundBasicColor(this, l_backgroundBasicColor)
        AllBinaryGameLayerManager__uset_foregroundBasicColor(this, l_foregroundBasicColor)
        var l_itemColorFactory int64 = ItemColorFactory__s_getInstance_0()
        _ = l_itemColorFactory
        if (jexc != 0) {
    return 0
    }
        jsetf_INVERT_PAINT(l_itemColorFactory, jm_intValue_0(AllBinaryGameLayerManager__uget_backgroundBasicColor(this)))
        if (jexc != 0) {
    return 0
    }
        jsetf_PAINT(l_itemColorFactory, jm_intValue_0(AllBinaryGameLayerManager__uget_foregroundBasicColor(this)))
        if (jexc != 0) {
    return 0
    }
        AllBinaryGameLayerManager__uset_gameInfo(this, l_gameInfo)
    return 0
    return 0
}
func AllBinaryGameLayerManager__new_3(p_backgroundBasicColor int64, p_foregroundBasicColor int64, p_gameInfo int64) int64 {
    AllBinaryGameLayerManager__clinit()
    var this int64 = jnew(jcid_AllBinaryGameLayerManager, jsize_AllBinaryGameLayerManager)
    _ = this
    AllBinaryGameLayerManager__init_3(this, p_backgroundBasicColor, p_foregroundBasicColor, p_gameInfo)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AllBinaryGameLayerManager__m_getLayerManager_0(this int64) int64 {
        return this
    return 0
    return 0
}
func AllBinaryGameLayerManager__m_init_0(this int64) int64 {
    return 0
    return 0
}
func AllBinaryGameLayerManager__m_getBackgroundBasicColor_0(this int64) int64 {
        return AllBinaryGameLayerManager__uget_backgroundBasicColor(this)
    return 0
    return 0
}
func AllBinaryGameLayerManager__m_setBackgroundBasicColor_1__pO(this int64, p_backgroundBasicColor int64) int64 {
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
        AllBinaryGameLayerManager__uset_backgroundBasicColor(this, l_backgroundBasicColor)
        jsetf_INVERT_PAINT(ItemColorFactory__s_getInstance_0(), jm_intValue_0(AllBinaryGameLayerManager__uget_backgroundBasicColor(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryGameLayerManager__m_getForegroundBasicColor_0(this int64) int64 {
        return AllBinaryGameLayerManager__uget_foregroundBasicColor(this)
    return 0
    return 0
}
func AllBinaryGameLayerManager__m_setForegroundBasicColor_1__pO(this int64, p_foregroundBasicColor int64) int64 {
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        AllBinaryGameLayerManager__uset_foregroundBasicColor(this, l_foregroundBasicColor)
        jsetf_PAINT(ItemColorFactory__s_getInstance_0(), jm_intValue_0(AllBinaryGameLayerManager__uget_foregroundBasicColor(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryGameLayerManager__m_getGameInfo_0(this int64) int64 {
        return AllBinaryGameLayerManager__uget_gameInfo(this)
    return 0
    return 0
}
func AllBinaryGameLayerManager__m_setGameInfo_1__pO(this int64, p_gameInfo int64) int64 {
    var l_gameInfo int64 = p_gameInfo
    _ = l_gameInfo
        AllBinaryGameLayerManager__uset_gameInfo(this, l_gameInfo)
    return 0
    return 0
}
func AllBinaryGameLayerManager__m_setLayerProcessorList_1__pO(this int64, p_list int64) int64 {
    var l_list int64 = p_list
    _ = l_list
        var l_layerProcessorInterfaceArray int64 = jr_newArray(jm_size_0(l_list))
        _ = l_layerProcessorInterfaceArray
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_layerProcessorInterfaceArray)
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N71323 bool = true
_ = jfirst_N71323
            for {
                if (!jfirst_N71323) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N71323 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jr_aset(l_layerProcessorInterfaceArray, l_index, jr_aget(jgetf_objectArray(l_list), l_index))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_setLayerProcessorArray_1__hA(this, l_layerProcessorInterfaceArray)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryGameLayerManager__m_setPlayerGameInputCompositeInterface_1__pO(this int64, p_playerGameInputCompositeInterface int64) int64 {
    var l_playerGameInputCompositeInterface int64 = p_playerGameInputCompositeInterface
    _ = l_playerGameInputCompositeInterface
        AllBinaryGameLayerManager__uset_playerGameInputCompositeInterface(this, l_playerGameInputCompositeInterface)
    return 0
    return 0
}
func AllBinaryGameLayerManager__m_getPlayerGameInputCompositeInterface_0(this int64) int64 {
        return AllBinaryGameLayerManager__uget_playerGameInputCompositeInterface(this)
    return 0
    return 0
}

