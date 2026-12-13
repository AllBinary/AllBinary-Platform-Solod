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
// jpackage org.allbinary.game.layer.building

// jclass BuildingInfoHudPaintable extends SelectionHudPaintable
// jfield BuildingInfoHudPaintable logUtil HEALTH productivityHud efficiencyHud healthHud maxHealthHud rtsLayer currentHealth
var BuildingInfoHudPaintable__sinit int64 = 0
var BuildingInfoHudPaintable__sv_instance int64 = 0
func BuildingInfoHudPaintable__sget_instance() int64 {
    BuildingInfoHudPaintable__clinit()
    return BuildingInfoHudPaintable__sv_instance
    return 0
}
func BuildingInfoHudPaintable__sset_instance(v int64) int64 {
    BuildingInfoHudPaintable__clinit()
    BuildingInfoHudPaintable__sv_instance = v
    return v
    return 0
}
func BuildingInfoHudPaintable__clinit() int64 {
    if (BuildingInfoHudPaintable__sinit != 0) {
        return 0
    }
    BuildingInfoHudPaintable__sinit = 1
    SelectionHudPaintable__clinit()
    BuildingInfoHudPaintable__sv_instance = BuildingInfoHudPaintable__new_0()
    return 0
    return 0
}
func BuildingInfoHudPaintable__initFields(this int64) int64 {
    BuildingInfoHudPaintable__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BuildingInfoHudPaintable__uset_HEALTH(this, jr_literal(&jls_18b4e5798d17, "Health:"))
    if (jexc != 0) {
        return 0
    }
    BuildingInfoHudPaintable__uset_rtsLayer(this, NullPathFindingLayer__sget_NULL_PATH_FINDING_LAYER())
    if (jexc != 0) {
        return 0
    }
    BuildingInfoHudPaintable__uset_currentHealth(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BuildingInfoHudPaintable__s_getInstance_0() int64 {
    BuildingInfoHudPaintable__clinit()
        return BuildingInfoHudPaintable__sget_instance()
    return 0
    return 0
}
func BuildingInfoHudPaintable__init_0(this int64) int64 {
    SelectionHudPaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BuildingInfoHudPaintable__initFields(this)
        var l_numberStringHudFactory int64 = NumberStringHudFactory__s_getInstance_0()
        _ = l_numberStringHudFactory
        if (jexc != 0) {
    return 0
    }
        var l_productivityHud int64 = jgetf_NULL_NUMBER_STRING_HUD(l_numberStringHudFactory)
        _ = l_productivityHud
        var l_efficiencyHud int64 = jgetf_NULL_NUMBER_STRING_HUD(l_numberStringHudFactory)
        _ = l_efficiencyHud
        var l_healthHud int64 = jgetf_NULL_NUMBER_STRING_HUD(l_numberStringHudFactory)
        _ = l_healthHud
        var l_maxHealthHud int64 = jgetf_NULL_NUMBER_STRING_HUD(l_numberStringHudFactory)
        _ = l_maxHealthHud
        for {
            var l_basicHudFactory int64 = BasicHudFactory__s_getInstance_0()
            _ = l_basicHudFactory
            if (jexc != 0) {
    break
    }
            var l_basicColor int64 = jm_getBasicColorP_0(this)
            _ = l_basicColor
            if (jexc != 0) {
    break
    }
            var l_textX int64 = BuildingInfoHudPaintable__uget_textX(this)
            _ = l_textX
            var l_y int64 = BuildingInfoHudPaintable__uget_y(this)
            _ = l_y
            l_productivityHud = BuildingNumberHud__new_9(jr_literal(&jls_7088b7e1034e, "Productivity:"), 999, l_basicHudFactory, l_basicColor, l_textX, l_y, 1, 0, 1)
            if (jexc != 0) {
    break
    }
            l_efficiencyHud = BuildingNumberHud__new_9(jr_literal(&jls_4fa82435e57d, "Efficiency:"), 999, l_basicHudFactory, l_basicColor, l_textX, l_y, 2, 0, 0)
            if (jexc != 0) {
    break
    }
            l_healthHud = BuildingNumberHud__new_9(BuildingInfoHudPaintable__uget_HEALTH(this), 99999, l_basicHudFactory, l_basicColor, l_textX, l_y, 3, 0, 1)
            if (jexc != 0) {
    break
    }
            l_maxHealthHud = BuildingNumberHud__new_9(jr_literal(&jls_2e8e8912f790, "/ "), 99999, l_basicHudFactory, l_basicColor, l_textX, l_y, 3, ji(jm_length_0(BuildingInfoHudPaintable__uget_HEALTH(this)) + 1), 0)
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(BuildingInfoHudPaintable__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_CONSTRUCTOR(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
        BuildingInfoHudPaintable__uset_productivityHud(this, l_productivityHud)
        BuildingInfoHudPaintable__uset_efficiencyHud(this, l_efficiencyHud)
        BuildingInfoHudPaintable__uset_healthHud(this, l_healthHud)
        BuildingInfoHudPaintable__uset_maxHealthHud(this, l_maxHealthHud)
    return 0
    return 0
}
func BuildingInfoHudPaintable__new_0() int64 {
    BuildingInfoHudPaintable__clinit()
    var this int64 = jnew(jcid_BuildingInfoHudPaintable, jsize_BuildingInfoHudPaintable)
    _ = this
    BuildingInfoHudPaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BuildingInfoHudPaintable__m_updateMeasurement_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        var l_font int64 = jm_getFont_0(l_graphics)
        _ = l_font
        if (jexc != 0) {
    return 0
    }
        var l_totalLength int64 = ji(jm_length_0(BuildingInfoHudPaintable__uget_HEALTH(this)) + jm_getTotalDigits_1__hI(MathUtil__s_getInstance_0(), BuildingInfoHudPaintable__uget_currentHealth(this)))
        _ = l_totalLength
        if (jexc != 0) {
    return 0
    }
        jm_setX_1__hU(BuildingInfoHudPaintable__uget_maxHealthHud(this), ji(BuildingInfoHudPaintable__uget_textX(this) + MyFontProcessor__s_defaultStringWidth_2__hOI__xFont_int(l_font, l_totalLength)))
        if (jexc != 0) {
    return 0
    }
        BuildingInfoHudPaintable__uset_myFontProcessor(this, MyFontProcessor__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BuildingInfoHudPaintable__m_setBasicColorP_1__pO(this int64, p_basicColor int64) int64 {
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        SelectionHudPaintable__m_setBasicColorP_1__hO__xBasicColor(this, l_basicColor)
        if (jexc != 0) {
    return 0
    }
        jm_setBasicColorP_1__hO__xBasicColor(BuildingInfoHudPaintable__uget_productivityHud(this), l_basicColor)
        if (jexc != 0) {
    return 0
    }
        jm_setBasicColorP_1__hO__xBasicColor(BuildingInfoHudPaintable__uget_efficiencyHud(this), l_basicColor)
        if (jexc != 0) {
    return 0
    }
        jm_setBasicColorP_1__hO__xBasicColor(BuildingInfoHudPaintable__uget_healthHud(this), l_basicColor)
        if (jexc != 0) {
    return 0
    }
        jm_setBasicColorP_1__hO__xBasicColor(BuildingInfoHudPaintable__uget_maxHealthHud(this), l_basicColor)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BuildingInfoHudPaintable__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        SelectionHudPaintable__m_paint_1__hO__xGraphics(this, l_graphics)
        if (jexc != 0) {
    return 0
    }
        jm_process_1__hO__xGraphics(BuildingInfoHudPaintable__uget_myFontProcessor(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        jm_paint_1__hO__xGraphics(BuildingInfoHudPaintable__uget_productivityHud(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        jm_paint_1__hO__xGraphics(BuildingInfoHudPaintable__uget_efficiencyHud(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        jm_paint_1__hO__xGraphics(BuildingInfoHudPaintable__uget_healthHud(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        jm_paint_1__hO__xGraphics(BuildingInfoHudPaintable__uget_maxHealthHud(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        jm_paintXY_3__hOUU(jm_getAnimationInterface_0(this), l_graphics, BuildingInfoHudPaintable__uget_imageX(this), BuildingInfoHudPaintable__uget_y(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BuildingInfoHudPaintable__m_updateSelectionInfo_0(this int64) int64 {
        var l_buildingLayer int64 = BuildingInfoHudPaintable__uget_rtsLayer(this)
        _ = l_buildingLayer
        jm_setName_1__hS(this, jm_getName_0(l_buildingLayer))
        if (jexc != 0) {
    return 0
    }
        jm_setAnimationInterface_1__hU(this, jm_getVerticleBuildAnimationInterface_0(l_buildingLayer))
        if (jexc != 0) {
    return 0
    }
        jm_set_1__hI(BuildingInfoHudPaintable__uget_productivityHud(this), jm_getProductivity_0(l_buildingLayer))
        if (jexc != 0) {
    return 0
    }
        jm_set_1__hI(BuildingInfoHudPaintable__uget_efficiencyHud(this), jidiv(jm_getEfficiency_0(l_buildingLayer), 100))
        if (jexc != 0) {
    return 0
    }
        BuildingInfoHudPaintable__uset_currentHealth(this, jm_getHealth_0(jm_getHealthInterface_0(l_buildingLayer)))
        if (jexc != 0) {
    return 0
    }
        jm_set_1__hI(BuildingInfoHudPaintable__uget_healthHud(this), BuildingInfoHudPaintable__uget_currentHealth(this))
        if (jexc != 0) {
    return 0
    }
        BuildingInfoHudPaintable__uset_myFontProcessor(this, BuildingInfoHudPaintable__uget_updateMyFontProcessor(this))
        jm_set_1__hI(BuildingInfoHudPaintable__uget_maxHealthHud(this), jm_getMaxHealth_0(jm_getHealthInterface_0(l_buildingLayer)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BuildingInfoHudPaintable__m_setRtsLayer_1__pO(this int64, p_rtsLayer int64) int64 {
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        BuildingInfoHudPaintable__uset_rtsLayer(this, l_rtsLayer)
    return 0
    return 0
}

// jclass BuildingNumberHud extends NumberStringHud
// jfield BuildingNumberHud baseTextX baseY row prefixLength positionBeforeMeasurement
// jouter BuildingNumberHud BuildingInfoHudPaintable
var BuildingNumberHud__sinit int64 = 0
func BuildingNumberHud__clinit() int64 {
    if (BuildingNumberHud__sinit != 0) {
        return 0
    }
    BuildingNumberHud__sinit = 1
    NumberStringHud__clinit()
    return 0
    return 0
}
func BuildingNumberHud__initFields(this int64) int64 {
    return 0
    return 0
}
func BuildingNumberHud__init_9(this int64, p_label int64, p_maximum int64, p_basicHudFactory int64, p_basicColor int64, p_baseTextX int64, p_baseY int64, p_row int64, p_prefixLength int64, p_positionBeforeMeasurement int64) int64 {
    var l_label int64 = p_label
    _ = l_label
    var l_maximum int64 = p_maximum
    _ = l_maximum
    var l_basicHudFactory int64 = p_basicHudFactory
    _ = l_basicHudFactory
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
    var l_baseTextX int64 = p_baseTextX
    _ = l_baseTextX
    var l_baseY int64 = p_baseY
    _ = l_baseY
    var l_row int64 = p_row
    _ = l_row
    var l_prefixLength int64 = p_prefixLength
    _ = l_prefixLength
    var l_positionBeforeMeasurement int64 = p_positionBeforeMeasurement
    _ = l_positionBeforeMeasurement
            NumberStringHud__init_6(this, l_label, l_maximum, jgetf_ABSOLUTE(l_basicHudFactory), jgetf_HORIZONTAL(l_basicHudFactory), 0, l_basicColor)
            if (jexc != 0) {
    return 0
    }
            BuildingNumberHud__initFields(this)
            BuildingNumberHud__uset_baseTextX(this, l_baseTextX)
            BuildingNumberHud__uset_baseY(this, l_baseY)
            BuildingNumberHud__uset_row(this, l_row)
            BuildingNumberHud__uset_prefixLength(this, l_prefixLength)
            BuildingNumberHud__uset_positionBeforeMeasurement(this, l_positionBeforeMeasurement)
    return 0
    return 0
}
func BuildingNumberHud__new_9(p_label int64, p_maximum int64, p_basicHudFactory int64, p_basicColor int64, p_baseTextX int64, p_baseY int64, p_row int64, p_prefixLength int64, p_positionBeforeMeasurement int64) int64 {
    BuildingNumberHud__clinit()
    var this int64 = jnew(jcid_BuildingNumberHud, jsize_BuildingNumberHud)
    _ = this
    BuildingNumberHud__init_9(this, p_label, p_maximum, p_basicHudFactory, p_basicColor, p_baseTextX, p_baseY, p_row, p_prefixLength, p_positionBeforeMeasurement)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BuildingNumberHud__m_updateMeasurement_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
            if jt(jnot(BuildingNumberHud__uget_positionBeforeMeasurement(this))) {
                NumberStringHud__m_updateMeasurement_1__hO__xGraphics(this, l_graphics)
                if (jexc != 0) {
    return 0
    }
            }
            var l_font int64 = jm_getFont_0(l_graphics)
            _ = l_font
            if (jexc != 0) {
    return 0
    }
            BuildingNumberHud__uset_updateMaxWidth(this, ji(BuildingNumberHud__uget_baseTextX(this) + ji(BuildingNumberHud__uget_prefixLength(this) * jm_getHeight_0(l_font))))
            if (jexc != 0) {
    return 0
    }
            BuildingNumberHud__uset_updateMaxHeight(this, ji(BuildingNumberHud__uget_baseY(this) + ji(BuildingNumberHud__uget_row(this) * jm_getHeight_0(l_font))))
            if (jexc != 0) {
    return 0
    }
            if jt(BuildingNumberHud__uget_positionBeforeMeasurement(this)) {
                NumberStringHud__m_updateMeasurement_1__hO__xGraphics(this, l_graphics)
                if (jexc != 0) {
    return 0
    }
            }
    return 0
    return 0
}
var jls_18b4e5798d17 int64 = 0
var jls_7088b7e1034e int64 = 0
var jls_4fa82435e57d int64 = 0
var jls_2e8e8912f790 int64 = 0

