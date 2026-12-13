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
// jpackage org.allbinary.graphics.form

// jclass CommandCurrentSelectionForm extends ScrollCurrentSelectionForm implements UpdateMyFontInterface
// jfield CommandCurrentSelectionForm selectedAnimationArray unSelectedAnimationArray
var CommandCurrentSelectionForm__sinit int64 = 0
func CommandCurrentSelectionForm__clinit() int64 {
    if (CommandCurrentSelectionForm__sinit != 0) {
        return 0
    }
    CommandCurrentSelectionForm__sinit = 1
    ScrollCurrentSelectionForm__clinit()
    return 0
    return 0
}
func CommandCurrentSelectionForm__initFields(this int64) int64 {
    CommandCurrentSelectionForm__uset_selectedAnimationArray(this, jr_newArray(16))
    if (jexc != 0) {
        return 0
    }
    CommandCurrentSelectionForm__uset_unSelectedAnimationArray(this, jr_newArray(16))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CommandCurrentSelectionForm__init_6(this int64, p_title int64, p_items int64, p_border int64, p_moveForSmallScreen int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    var l_title int64 = p_title
    _ = l_title
    var l_items int64 = p_items
    _ = l_items
    var l_border int64 = p_border
    _ = l_border
    var l_moveForSmallScreen int64 = p_moveForSmallScreen
    _ = l_moveForSmallScreen
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        ScrollCurrentSelectionForm__init_8(this, l_title, l_items, ItemPaintableFactory__s_getInstance_0(), l_border, (-3), l_moveForSmallScreen, l_backgroundBasicColor, l_foregroundBasicColor)
        if (jexc != 0) {
    return 0
    }
        CommandCurrentSelectionForm__initFields(this)
        jm_initAnimations_0(this)
        if (jexc != 0) {
    return 0
    }
        jm_addAll_1__hA(this, l_items)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CommandCurrentSelectionForm__new_6(p_title int64, p_items int64, p_border int64, p_moveForSmallScreen int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    CommandCurrentSelectionForm__clinit()
    var this int64 = jnew(jcid_CommandCurrentSelectionForm, jsize_CommandCurrentSelectionForm)
    _ = this
    CommandCurrentSelectionForm__init_6(this, p_title, p_items, p_border, p_moveForSmallScreen, p_backgroundBasicColor, p_foregroundBasicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CommandCurrentSelectionForm__m_updateMeasurement_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_updateAll_2__hOU(this, l_graphics, jm_getAllitems_0(this))
        if (jexc != 0) {
    return 0
    }
        ScrollCurrentSelectionForm__m_updateMeasurement_1__hO__xGraphics(this, l_graphics)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CommandCurrentSelectionForm__m_initAnimations_0(this int64) int64 {
        var l_nullAnimation int64 = jm_getInstance_1__hI(NullAnimationFactory__s_getFactoryInstance_0(), 0)
        _ = l_nullAnimation
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = jr_alen(CommandCurrentSelectionForm__uget_selectedAnimationArray(this))
        _ = l_index
            var jfirst_N75437 bool = true
_ = jfirst_N75437
            for {
                jfirst_N75437 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            jr_aset(CommandCurrentSelectionForm__uget_selectedAnimationArray(this), l_index, l_nullAnimation)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = jr_alen(CommandCurrentSelectionForm__uget_unSelectedAnimationArray(this))
        _ = l_index
            var jfirst_N75551 bool = true
_ = jfirst_N75551
            for {
                jfirst_N75551 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            jr_aset(CommandCurrentSelectionForm__uget_unSelectedAnimationArray(this), l_index, l_nullAnimation)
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
func CommandCurrentSelectionForm__m_addAll_1__pA(this int64, p_items int64) int64 {
    var l_items int64 = p_items
    _ = l_items
        {
            var l_index int64 = jr_alen(l_items)
        _ = l_index
            var jfirst_N75690 bool = true
_ = jfirst_N75690
            for {
                jfirst_N75690 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            jm_addAt_2__hIO(this, l_index, jr_aget(l_items, l_index))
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
func CommandCurrentSelectionForm__m_addAt_2__pIO(this int64, p_index int64, p_item int64) int64 {
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
        var l_basicColorFactory int64 = BasicColorFactory__s_getInstance_0()
        _ = l_basicColorFactory
        if (jexc != 0) {
    return 0
    }
        var l_buttonColor int64 = jgetf_TRANSPARENT_GREY(l_basicColorFactory)
        _ = l_buttonColor
        var l_selectedButtonColor int64 = jgetf_TRANSPARENT_RED(l_basicColorFactory)
        _ = l_selectedButtonColor
        var l_width int64 = jm_getMinimumWidth_0(l_item)
        _ = l_width
        if (jexc != 0) {
    return 0
    }
        var l_height int64 = jm_getMinimumHeight_0(l_item)
        _ = l_height
        if (jexc != 0) {
    return 0
    }
        var l_adjustedBorder int64 = 3
        _ = l_adjustedBorder
        var l_offset int64 = ji(0 - (ji(CommandCurrentSelectionForm__uget_halfBorder(this) + l_adjustedBorder)))
        _ = l_offset
        var l_rectWidth int64 = ji(ji(l_width + CommandCurrentSelectionForm__uget_border(this)) - l_adjustedBorder)
        _ = l_rectWidth
        var l_rectHeight int64 = ji(ji(l_height + CommandCurrentSelectionForm__uget_border(this)) - l_adjustedBorder)
        _ = l_rectHeight
        if jt(jb(jt(J2MEUtil__s_isJ2ME_0()) || jt(J2MEUtil__s_isHTML_0()))) {
            jr_aset(CommandCurrentSelectionForm__uget_selectedAnimationArray(this), l_index, RectangleAdjustedAnimation__new_5(l_rectWidth, l_rectHeight, l_offset, l_offset, l_selectedButtonColor))
            if (jexc != 0) {
    return 0
    }
        } else {
            jr_aset(CommandCurrentSelectionForm__uget_selectedAnimationArray(this), l_index, RectangleFilledAdjustedAnimation__new_5(l_rectWidth, l_rectHeight, l_offset, l_offset, l_selectedButtonColor))
            if (jexc != 0) {
    return 0
    }
        }
        l_adjustedBorder = 4
        if jt(jb(jt(J2MEUtil__s_isJ2ME_0()) || jt(J2MEUtil__s_isHTML_0()))) {
            jr_aset(CommandCurrentSelectionForm__uget_unSelectedAnimationArray(this), l_index, RectangleAdjustedAnimation__new_5(l_rectWidth, l_rectHeight, l_offset, l_offset, l_buttonColor))
            if (jexc != 0) {
    return 0
    }
        } else {
            jr_aset(CommandCurrentSelectionForm__uget_unSelectedAnimationArray(this), l_index, RectangleFilledAdjustedAnimation__new_5(l_rectWidth, l_rectHeight, l_offset, l_offset, l_buttonColor))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func CommandCurrentSelectionForm__m_updateAll_2__pOA(this int64, p_graphics int64, p_items int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_items int64 = p_items
    _ = l_items
        {
            var l_index int64 = jr_alen(l_items)
        _ = l_index
            var jfirst_N76875 bool = true
_ = jfirst_N76875
            for {
                jfirst_N76875 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            jm_preMeasurement_1__hO__xGraphics(jr_aget(l_items, l_index), l_graphics)
            if (jexc != 0) {
    break
    }
            jm_updateAt_2__hIO(this, l_index, jr_aget(l_items, l_index))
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
func CommandCurrentSelectionForm__m_updateAt_2__pIO(this int64, p_index int64, p_item int64) int64 {
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
        var l_basicColorFactory int64 = BasicColorFactory__s_getInstance_0()
        _ = l_basicColorFactory
        if (jexc != 0) {
    return 0
    }
        var l_buttonColor int64 = jgetf_TRANSPARENT_GREY(l_basicColorFactory)
        _ = l_buttonColor
        var l_selectedButtonColor int64 = jgetf_TRANSPARENT_RED(l_basicColorFactory)
        _ = l_selectedButtonColor
        var l_width int64 = jm_getMinimumWidth_0(l_item)
        _ = l_width
        if (jexc != 0) {
    return 0
    }
        var l_height int64 = jm_getMinimumHeight_0(l_item)
        _ = l_height
        if (jexc != 0) {
    return 0
    }
        var l_adjustedBorder int64 = 3
        _ = l_adjustedBorder
        var l_offset int64 = ji(0 - (ji(CommandCurrentSelectionForm__uget_halfBorder(this) + l_adjustedBorder)))
        _ = l_offset
        var l_rectWidth int64 = ji(ji(l_width + CommandCurrentSelectionForm__uget_border(this)) - l_adjustedBorder)
        _ = l_rectWidth
        var l_rectHeight int64 = ji(ji(l_height + CommandCurrentSelectionForm__uget_border(this)) - l_adjustedBorder)
        _ = l_rectHeight
        if jt(jb(jt(J2MEUtil__s_isJ2ME_0()) || jt(J2MEUtil__s_isHTML_0()))) {
            var l_rectangleAdjustedAnimation int64 = jr_aget(CommandCurrentSelectionForm__uget_selectedAnimationArray(this), l_index)
            _ = l_rectangleAdjustedAnimation
            if (jexc != 0) {
    return 0
    }
            jm_setWidth_1__hI(l_rectangleAdjustedAnimation, l_rectWidth)
            if (jexc != 0) {
    return 0
    }
            jm_setHeight_1__hI(l_rectangleAdjustedAnimation, l_rectHeight)
            if (jexc != 0) {
    return 0
    }
            jm_setOffsetX_1__hI(l_rectangleAdjustedAnimation, l_offset)
            if (jexc != 0) {
    return 0
    }
            jm_setOffsetY_1__hI(l_rectangleAdjustedAnimation, l_offset)
            if (jexc != 0) {
    return 0
    }
            jm_setBasicColorP_1__hO__xBasicColor(l_rectangleAdjustedAnimation, l_selectedButtonColor)
            if (jexc != 0) {
    return 0
    }
        } else {
            var l_rectangleAdjustedAnimation int64 = jr_aget(CommandCurrentSelectionForm__uget_selectedAnimationArray(this), l_index)
            _ = l_rectangleAdjustedAnimation
            if (jexc != 0) {
    return 0
    }
            jm_setWidth_1__hI(l_rectangleAdjustedAnimation, l_rectWidth)
            if (jexc != 0) {
    return 0
    }
            jm_setHeight_1__hI(l_rectangleAdjustedAnimation, l_rectHeight)
            if (jexc != 0) {
    return 0
    }
            jm_setOffsetX_1__hI(l_rectangleAdjustedAnimation, l_offset)
            if (jexc != 0) {
    return 0
    }
            jm_setOffsetY_1__hI(l_rectangleAdjustedAnimation, l_offset)
            if (jexc != 0) {
    return 0
    }
            jm_setBasicColorP_1__hO__xBasicColor(l_rectangleAdjustedAnimation, l_selectedButtonColor)
            if (jexc != 0) {
    return 0
    }
        }
        l_adjustedBorder = 4
        if jt(jb(jt(J2MEUtil__s_isJ2ME_0()) || jt(J2MEUtil__s_isHTML_0()))) {
            var l_rectangleAdjustedAnimation int64 = jr_aget(CommandCurrentSelectionForm__uget_unSelectedAnimationArray(this), l_index)
            _ = l_rectangleAdjustedAnimation
            if (jexc != 0) {
    return 0
    }
            jm_setWidth_1__hI(l_rectangleAdjustedAnimation, l_rectWidth)
            if (jexc != 0) {
    return 0
    }
            jm_setHeight_1__hI(l_rectangleAdjustedAnimation, l_rectHeight)
            if (jexc != 0) {
    return 0
    }
            jm_setOffsetX_1__hI(l_rectangleAdjustedAnimation, l_offset)
            if (jexc != 0) {
    return 0
    }
            jm_setOffsetY_1__hI(l_rectangleAdjustedAnimation, l_offset)
            if (jexc != 0) {
    return 0
    }
            jm_setBasicColorP_1__hO__xBasicColor(l_rectangleAdjustedAnimation, l_buttonColor)
            if (jexc != 0) {
    return 0
    }
        } else {
            var l_rectangleAdjustedAnimation int64 = jr_aget(CommandCurrentSelectionForm__uget_unSelectedAnimationArray(this), l_index)
            _ = l_rectangleAdjustedAnimation
            if (jexc != 0) {
    return 0
    }
            jm_setWidth_1__hI(l_rectangleAdjustedAnimation, l_rectWidth)
            if (jexc != 0) {
    return 0
    }
            jm_setHeight_1__hI(l_rectangleAdjustedAnimation, l_rectHeight)
            if (jexc != 0) {
    return 0
    }
            jm_setOffsetX_1__hI(l_rectangleAdjustedAnimation, l_offset)
            if (jexc != 0) {
    return 0
    }
            jm_setOffsetY_1__hI(l_rectangleAdjustedAnimation, l_offset)
            if (jexc != 0) {
    return 0
    }
            jm_setBasicColorP_1__hO__xBasicColor(l_rectangleAdjustedAnimation, l_buttonColor)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func CommandCurrentSelectionForm__m_getSelectedCommand_0(this int64) int64 {
        var l_index int64 = ScrollCurrentSelectionForm__m_getSelectedIndex_0(this)
        _ = l_index
        if (jexc != 0) {
    return 0
    }
        var l_commandTextItem int64 = jm_get_1__hI(this, l_index)
        _ = l_commandTextItem
        if (jexc != 0) {
    return 0
    }
        return jm_getCommand_0(l_commandTextItem)
    return 0
    return 0
}
func CommandCurrentSelectionForm__m_append_1__pO(this int64, p_item int64) int64 {
    var l_item int64 = p_item
    _ = l_item
        var l_result int64 = ScrollCurrentSelectionForm__m_append_1__hO__xABCustomItem(this, l_item)
        _ = l_result
        if (jexc != 0) {
    return 0
    }
        jm_addAt_2__hIO__xint_ABCustomItem(this, l_result, l_item)
        if (jexc != 0) {
    return 0
    }
        return l_result
    return 0
    return 0
}
func CommandCurrentSelectionForm__m_delete_1__pI(this int64, p_itemNum int64) int64 {
    var l_itemNum int64 = p_itemNum
    _ = l_itemNum
        ScrollCurrentSelectionForm__m_delete_1__hI(this, l_itemNum)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CommandCurrentSelectionForm__m_deleteAll_0(this int64) int64 {
        jm_initAnimations_0(this)
        if (jexc != 0) {
    return 0
    }
        ScrollCurrentSelectionForm__m_deleteAll_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CommandCurrentSelectionForm__m_insert_2__pIO(this int64, p_itemNum int64, p_item int64) int64 {
    var l_itemNum int64 = p_itemNum
    _ = l_itemNum
    var l_item int64 = p_item
    _ = l_item
        ScrollCurrentSelectionForm__m_insert_2__hIO__xint_ABCustomItem(this, l_itemNum, l_item)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CommandCurrentSelectionForm__m_set_2__pIO(this int64, p_itemNum int64, p_item int64) int64 {
    var l_itemNum int64 = p_itemNum
    _ = l_itemNum
    var l_item int64 = p_item
    _ = l_item
        ScrollCurrentSelectionForm__m_set_2__hIO__xint_ABCustomItem(this, l_itemNum, l_item)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CommandCurrentSelectionForm__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_process_1__hO__xGraphics(CommandCurrentSelectionForm__uget_myFontProcessor(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        ScrollCurrentSelectionForm__m_paint_1__hO__xGraphics(this, l_graphics)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CommandCurrentSelectionForm__m_paintItem_5__pOIOII(this int64, p_graphics int64, p_index int64, p_item int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_paintXY_3__hOII__xGraphics_int_int(jr_aget(CommandCurrentSelectionForm__uget_selectedAnimationArray(this), l_index), l_graphics, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
        return ScrollCurrentSelectionForm__m_paintItem_5__hOIOII__xGraphics_int_ABCustomItem_int_int(this, l_graphics, l_index, l_item, l_x, l_y)
    return 0
    return 0
}
func CommandCurrentSelectionForm__m_paintUnselectedItem_5__pOIOII(this int64, p_graphics int64, p_index int64, p_item int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_paintXY_3__hOII__xGraphics_int_int(jr_aget(CommandCurrentSelectionForm__uget_unSelectedAnimationArray(this), l_index), l_graphics, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
        return ScrollCurrentSelectionForm__m_paintUnselectedItem_5__hOIOII__xGraphics_int_ABCustomItem_int_int(this, l_graphics, l_index, l_item, l_x, l_y)
    return 0
    return 0
}

