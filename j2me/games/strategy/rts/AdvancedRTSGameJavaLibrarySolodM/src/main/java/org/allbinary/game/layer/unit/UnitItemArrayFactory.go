// 
// AllBinary Open License Version 1 
// Copyright (c) 2006 AllBinary 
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
// jpackage org.allbinary.game.layer.unit

// jclass UnitItemArrayFactory extends Object implements ItemArraySingletonFactoryInterface
// jfield UnitItemArrayFactory commonSeps basicColor resources
var UnitItemArrayFactory__sinit int64 = 0
var UnitItemArrayFactory__sv_ITEMS int64 = 0
func UnitItemArrayFactory__sget_ITEMS() int64 {
    UnitItemArrayFactory__clinit()
    return UnitItemArrayFactory__sv_ITEMS
    return 0
}
func UnitItemArrayFactory__sset_ITEMS(v int64) int64 {
    UnitItemArrayFactory__clinit()
    UnitItemArrayFactory__sv_ITEMS = v
    return v
    return 0
}
func UnitItemArrayFactory__clinit() int64 {
    if (UnitItemArrayFactory__sinit != 0) {
        return 0
    }
    UnitItemArrayFactory__sinit = 1
    Object__clinit()
    UnitItemArrayFactory__sv_ITEMS = jgetf_CUSTOM_ITEM_ARRAY(CustomItemUtil__s_getInstance_0())
    return 0
    return 0
}
func UnitItemArrayFactory__initFields(this int64) int64 {
    UnitItemArrayFactory__uset_commonSeps(this, CommonSeps__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    UnitItemArrayFactory__uset_basicColor(this, jgetf_WHITE(BasicColorFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func UnitItemArrayFactory__init_1(this int64, p_resources int64) int64 {
    var l_resources int64 = p_resources
    _ = l_resources
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    UnitItemArrayFactory__initFields(this)
        UnitItemArrayFactory__uset_resources(this, l_resources)
    return 0
    return 0
}
func UnitItemArrayFactory__new_1(p_resources int64) int64 {
    UnitItemArrayFactory__clinit()
    var this int64 = jnew(jcid_UnitItemArrayFactory, jsize_UnitItemArrayFactory)
    _ = this
    UnitItemArrayFactory__init_1(this, p_resources)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func UnitItemArrayFactory__m_createFlagItem_2__pOO(this int64, p_flagResources int64, p_layerInterfaceFactoryInterface int64) int64 {
    var l_flagResources int64 = p_flagResources
    _ = l_flagResources
    var l_layerInterfaceFactoryInterface int64 = p_layerInterfaceFactoryInterface
    _ = l_layerInterfaceFactoryInterface
        var l_name int64 = jgetf_NAME(l_flagResources)
        _ = l_name
        var l_index int64 = jm_indexOf_1__hS(l_name, jgetf_SPACE(UnitItemArrayFactory__uget_commonSeps(this)))
        _ = l_index
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_index >= 0)) {
            l_name = jm_substring_1__hI(l_name, l_index)
            if (jexc != 0) {
    return 0
    }
        }
        return jm_createNamedFlagItem_3__hOSO__xFlagGameResources_String_LayerInterfaceFactoryInterface(this, l_flagResources, l_name, l_layerInterfaceFactoryInterface)
    return 0
    return 0
}
func UnitItemArrayFactory__m_createNamedFlagItem_3__pOSO(this int64, p_flagResources int64, p_name int64, p_layerInterfaceFactoryInterface int64) int64 {
    var l_flagResources int64 = p_flagResources
    _ = l_flagResources
    var l_name int64 = p_name
    _ = l_name
    var l_layerInterfaceFactoryInterface int64 = p_layerInterfaceFactoryInterface
    _ = l_layerInterfaceFactoryInterface
        var l_IMAGE_CACHE int64 = GameFeatureImageCacheFactory__s_getInstance_0()
        _ = l_IMAGE_CACHE
        if (jexc != 0) {
    return 0
    }
        var l_image int64 = jm_getWithKey_1__hS(l_IMAGE_CACHE, jgetf_RESOURCE_ICON(l_flagResources))
        _ = l_image
        if (jexc != 0) {
    return 0
    }
        var l_item int64 = LayerInterfaceFactoryImageItem__new_7(l_name, l_image, LcduiImageItem__sget_LAYOUT_DEFAULT(), jgetf_NAME(l_flagResources), UnitItemArrayFactory__uget_basicColor(this), jr_aput(jr_newArray(1), 0, RTSLayerTextAnimation__new_2(jgetf_DRAGGABLE(RTSGameStrings__s_getInstance_0()), l_image)), l_layerInterfaceFactoryInterface)
        _ = l_item
        if (jexc != 0) {
    return 0
    }
        return l_item
    return 0
    return 0
}
func UnitItemArrayFactory__m_getItems_0(this int64) int64 {
        return UnitItemArrayFactory__sget_ITEMS()
    return 0
    return 0
}
func UnitItemArrayFactory__m_getResources_0(this int64) int64 {
        return UnitItemArrayFactory__uget_resources(this)
    return 0
    return 0
}
func UnitItemArrayFactory__m_indexOf_1__pO(this int64, p_basicGameResources int64) int64 {
    var l_basicGameResources int64 = p_basicGameResources
    _ = l_basicGameResources
        {
            var l_index int64 = ji(jr_alen(UnitItemArrayFactory__uget_resources(this)) - 1)
        _ = l_index
            var jfirst_N78920 bool = true
_ = jfirst_N78920
            for {
                if (!jfirst_N78920) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N78920 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            if jt(jb(jr_aget(UnitItemArrayFactory__uget_resources(this), l_index) == l_basicGameResources)) {
                return l_index
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return (-1)
    return 0
    return 0
}

