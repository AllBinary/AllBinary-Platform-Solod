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
// jpackage org.allbinary.game.layer.geological.resources

// jclass GeologicalResourceInfoHudPaintable extends WaypointInfoHudPaintable
// jfield GeologicalResourceInfoHudPaintable keyvalueDrawString fontHeight
var GeologicalResourceInfoHudPaintable__sinit int64 = 0
var GeologicalResourceInfoHudPaintable__sv_RESOURCES int64 = 0
func GeologicalResourceInfoHudPaintable__sget_RESOURCES() int64 {
    GeologicalResourceInfoHudPaintable__clinit()
    return GeologicalResourceInfoHudPaintable__sv_RESOURCES
    return 0
}
func GeologicalResourceInfoHudPaintable__sset_RESOURCES(v int64) int64 {
    GeologicalResourceInfoHudPaintable__clinit()
    GeologicalResourceInfoHudPaintable__sv_RESOURCES = v
    return v
    return 0
}
func GeologicalResourceInfoHudPaintable__clinit() int64 {
    if (GeologicalResourceInfoHudPaintable__sinit != 0) {
        return 0
    }
    GeologicalResourceInfoHudPaintable__sinit = 1
    WaypointInfoHudPaintable__clinit()
    GeologicalResourceInfoHudPaintable__sv_RESOURCES = jr_literal(&jls_4fa638756a41, "Resources: ")
    return 0
    return 0
}
func GeologicalResourceInfoHudPaintable__initFields(this int64) int64 {
    GeologicalResourceInfoHudPaintable__uset_fontHeight(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GeologicalResourceInfoHudPaintable__init_0(this int64) int64 {
    WaypointInfoHudPaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GeologicalResourceInfoHudPaintable__initFields(this)
        GeologicalResourceInfoHudPaintable__uset_keyvalueDrawString(this, KeyValueDrawCharArray__new_2(GeologicalResourceInfoHudPaintable__sget_RESOURCES(), GeologicalResourceInfoHudPaintable__uget_textX(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GeologicalResourceInfoHudPaintable__new_0() int64 {
    GeologicalResourceInfoHudPaintable__clinit()
    var this int64 = jnew(jcid_GeologicalResourceInfoHudPaintable, jsize_GeologicalResourceInfoHudPaintable)
    _ = this
    GeologicalResourceInfoHudPaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GeologicalResourceInfoHudPaintable__m_updateMeasurement_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        WaypointInfoHudPaintable__m_updateMeasurement_1__hO__xGraphics(this, l_graphics)
        if (jexc != 0) {
    return 0
    }
        var l_font int64 = jm_getFont_0(l_graphics)
        _ = l_font
        if (jexc != 0) {
    return 0
    }
        GeologicalResourceInfoHudPaintable__uset_fontHeight(this, (ji(2 * jm_getHeight_0(l_font))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GeologicalResourceInfoHudPaintable__m_updateSelectionInfo_0(this int64) int64 {
        WaypointInfoHudPaintable__m_updateSelectionInfo_0(this)
        if (jexc != 0) {
    return 0
    }
        var l_rtsLayer int64 = GeologicalResourceInfoHudPaintable__uget_rtsLayerP(this)
        _ = l_rtsLayer
        var l_list int64 = jm_getOccupyingGeographicMapCellPositionList_0(jgetf_geographicMapCellPositionAreaBase(l_rtsLayer))
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        var l_total int64 = 0
        _ = l_total
        {
            var l_index int64 = jm_size_0(l_list)
        _ = l_index
            var jfirst_N77138 bool = true
_ = jfirst_N77138
            for {
                jfirst_N77138 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            var l_geographicMapCellPosition int64 = jm_get_1__hI(l_list, l_index)
            _ = l_geographicMapCellPosition
            if (jexc != 0) {
    break
    }
            l_total = ji(l_total + jm_getTotal_0(jm_getGeologicalResource_0(l_geographicMapCellPosition)))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_update_2__hUI(GeologicalResourceInfoHudPaintable__uget_keyvalueDrawString(this), jm_getCharArray_1__hI(jm_getPrimitiveLongUtil_0(this), l_total), jm_getCurrentTotalDigits_0(jm_getPrimitiveLongUtil_0(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GeologicalResourceInfoHudPaintable__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        WaypointInfoHudPaintable__m_paint_1__hO__xGraphics(this, l_graphics)
        if (jexc != 0) {
    return 0
    }
        jm_paint_2__hOU(GeologicalResourceInfoHudPaintable__uget_keyvalueDrawString(this), l_graphics, (ji(GeologicalResourceInfoHudPaintable__uget_y(this) + GeologicalResourceInfoHudPaintable__uget_fontHeight(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_4fa638756a41 int64 = 0

