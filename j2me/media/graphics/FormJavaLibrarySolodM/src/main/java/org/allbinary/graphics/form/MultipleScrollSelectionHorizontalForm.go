// Generated Code Do Not Modify
// jpackage org.allbinary.graphics.form

// jclass MultipleScrollSelectionHorizontalForm extends ScrollSelectionForm implements UpdateMyFontInterface
// jfield MultipleScrollSelectionHorizontalForm rectPaintable multipleScrollSelectionHorizontalFormTypeItemIndexPaintable backgroundColor myFontProcessor logged fontHeight
var MultipleScrollSelectionHorizontalForm__sinit int64 = 0
func MultipleScrollSelectionHorizontalForm__clinit() int64 {
    if (MultipleScrollSelectionHorizontalForm__sinit != 0) {
        return 0
    }
    MultipleScrollSelectionHorizontalForm__sinit = 1
    ScrollSelectionForm__clinit()
    return 0
    return 0
}
func MultipleScrollSelectionHorizontalForm__initFields(this int64) int64 {
    MultipleScrollSelectionHorizontalForm__uset_rectPaintable(this, NullPaintable__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    MultipleScrollSelectionHorizontalForm__uset_multipleScrollSelectionHorizontalFormTypeItemIndexPaintable(this, ItemIndexPaintable__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    MultipleScrollSelectionHorizontalForm__uset_backgroundColor(this, jm_intValue_0(jgetf_TRANSPARENT_GREY(BasicColorFactory__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    MultipleScrollSelectionHorizontalForm__uset_myFontProcessor(this, UpdateMyFontProcessor__new_1(this))
    if (jexc != 0) {
        return 0
    }
    MultipleScrollSelectionHorizontalForm__uset_logged(this, 0)
    if (jexc != 0) {
        return 0
    }
    MultipleScrollSelectionHorizontalForm__uset_fontHeight(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func MultipleScrollSelectionHorizontalForm__s_createForm_7__pSAOOIOO(p_title int64, p_items int64, p_rectangle int64, p_formType int64, p_border int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    MultipleScrollSelectionHorizontalForm__clinit()
    var l_title int64 = p_title
    _ = l_title
    var l_items int64 = p_items
    _ = l_items
    var l_rectangle int64 = p_rectangle
    _ = l_rectangle
    var l_formType int64 = p_formType
    _ = l_formType
    var l_border int64 = p_border
    _ = l_border
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        var l_scrollSelectionForm int64 = MultipleScrollSelectionHorizontalForm__new_6(l_title, l_items, ItemPaintableFactory__s_getInstance_0(), l_border, l_backgroundBasicColor, l_foregroundBasicColor)
        _ = l_scrollSelectionForm
        if (jexc != 0) {
    return 0
    }
        jm_init_2__hOO__xRectangle_FormType(l_scrollSelectionForm, l_rectangle, l_formType)
        if (jexc != 0) {
    return 0
    }
        return l_scrollSelectionForm
    return 0
    return 0
}
func MultipleScrollSelectionHorizontalForm__init_6(this int64, p_title int64, p_items int64, p_formPaintableFactory int64, p_border int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    var l_title int64 = p_title
    _ = l_title
    var l_items int64 = p_items
    _ = l_items
    var l_formPaintableFactory int64 = p_formPaintableFactory
    _ = l_formPaintableFactory
    var l_border int64 = p_border
    _ = l_border
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        ScrollSelectionForm__init_7(this, l_title, l_items, l_formPaintableFactory, l_border, 3, l_backgroundBasicColor, l_foregroundBasicColor)
        if (jexc != 0) {
    return 0
    }
        MultipleScrollSelectionHorizontalForm__initFields(this)
        if jt(jb(jt(J2MEUtil__s_isJ2ME_0()) || jt(J2MEUtil__s_isHTML_0()))) {
        } else {
            MultipleScrollSelectionHorizontalForm__uset_rectPaintable(this, MultipleScrollSelectionFormRectPaintable__new_1(this))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func MultipleScrollSelectionHorizontalForm__new_6(p_title int64, p_items int64, p_formPaintableFactory int64, p_border int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    MultipleScrollSelectionHorizontalForm__clinit()
    var this int64 = jnew(jcid_MultipleScrollSelectionHorizontalForm, jsize_MultipleScrollSelectionHorizontalForm)
    _ = this
    MultipleScrollSelectionHorizontalForm__init_6(this, p_title, p_items, p_formPaintableFactory, p_border, p_backgroundBasicColor, p_foregroundBasicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MultipleScrollSelectionHorizontalForm__m_fillRect_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_setColor_1__hI(l_graphics, MultipleScrollSelectionHorizontalForm__uget_backgroundColor(this))
        if (jexc != 0) {
    return 0
    }
        jm_fillRect_4__hUUII(l_graphics, MultipleScrollSelectionHorizontalForm__uget_x(this), MultipleScrollSelectionHorizontalForm__uget_y(this), jm_getWidth_0(MultipleScrollSelectionHorizontalForm__uget_rectangle(this)), jm_getHeight_0(MultipleScrollSelectionHorizontalForm__uget_rectangle(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MultipleScrollSelectionHorizontalForm__m_init_2__pOO(this int64, p_rectangle int64, p_formType int64) int64 {
    var l_rectangle int64 = p_rectangle
    _ = l_rectangle
    var l_formType int64 = p_formType
    _ = l_formType
        ScrollSelectionForm__m_init_2__hOO__xRectangle_FormType(this, l_rectangle, l_formType)
        if (jexc != 0) {
    return 0
    }
        var l_formTypeFactory int64 = FormTypeFactory__s_getInstance_0()
        _ = l_formTypeFactory
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_formType == jgetf_HORIZONTAL_FORM(l_formTypeFactory))) {
            MultipleScrollSelectionHorizontalForm__uset_multipleScrollSelectionHorizontalFormTypeItemIndexPaintable(this, MultipleScrollSelectionFormHorizontalPaintable__new_1(this))
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(l_formType == jgetf_VERTICAL_CENTER_FORM(l_formTypeFactory))) {
            MultipleScrollSelectionHorizontalForm__uset_multipleScrollSelectionHorizontalFormTypeItemIndexPaintable(this, MultipleScrollSelectionFormVerticalPaintable__new_1(this))
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(l_formType == jgetf_NULL_FORM_TYPE(l_formTypeFactory))) {
        } else {
            jthrow(Exception__new_1(jgetf_UNK(l_formTypeFactory)))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func MultipleScrollSelectionHorizontalForm__m_updateMeasurement_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        var l_font int64 = jm_getFont_0(l_graphics)
        _ = l_font
        if (jexc != 0) {
    return 0
    }
        MultipleScrollSelectionHorizontalForm__uset_fontHeight(this, jm_getHeight_0(l_font))
        if (jexc != 0) {
    return 0
    }
        MultipleScrollSelectionHorizontalForm__uset_myFontProcessor(this, MyFontProcessor__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MultipleScrollSelectionHorizontalForm__m_paintHorizontal_5__pOIOII(this int64, p_graphics int64, p_index int64, p_item int64, p_dx int64, p_dy int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
        var l_dx2 int64 = ji(jm_paintItem_5__hOIOII__xGraphics_int_ABCustomItem_int_int(this, l_graphics, l_index, l_item, l_dx, l_dy) + MultipleScrollSelectionHorizontalForm__uget_border(this))
        _ = l_dx2
        if (jexc != 0) {
    return 0
    }
        jm_paint_4__hOIII__xGraphics_int_int_int(MultipleScrollSelectionHorizontalForm__uget_paintable(this), l_graphics, l_index, l_dx, l_dy)
        if (jexc != 0) {
    return 0
    }
        l_dx = l_dx2
        return l_dx
    return 0
    return 0
}
func MultipleScrollSelectionHorizontalForm__m_paintVertical_5__pOIOII(this int64, p_graphics int64, p_index int64, p_item int64, p_dx int64, p_dy int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
        jm_paintItem_5__hOIOII__xGraphics_int_ABCustomItem_int_int(this, l_graphics, l_index, l_item, l_dx, l_dy)
        if (jexc != 0) {
    return 0
    }
        jm_paint_4__hOIII__xGraphics_int_int_int(MultipleScrollSelectionHorizontalForm__uget_paintable(this), l_graphics, l_index, l_dx, l_dy)
        if (jexc != 0) {
    return 0
    }
        return l_dx
    return 0
    return 0
}
func MultipleScrollSelectionHorizontalForm__m_getStartIndex_0(this int64) int64 {
        return jm_getSelectedIndex_0(this)
    return 0
    return 0
}
func MultipleScrollSelectionHorizontalForm__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        for {
            jm_process_1__hO__xGraphics(MultipleScrollSelectionHorizontalForm__uget_myFontProcessor(this), l_graphics)
            if (jexc != 0) {
    break
    }
            var l_start int64 = jm_getStartIndex_0(this)
            _ = l_start
            if (jexc != 0) {
    break
    }
            var l_size int64 = jm_size_0(this)
            _ = l_size
            if (jexc != 0) {
    break
    }
            var l_dx int64 = MultipleScrollSelectionHorizontalForm__uget_x(this)
            _ = l_dx
            var l_dy int64 = MultipleScrollSelectionHorizontalForm__uget_y(this)
            _ = l_dy
            jm_paint_1__hO__xGraphics(MultipleScrollSelectionHorizontalForm__uget_rectPaintable(this), l_graphics)
            if (jexc != 0) {
    break
    }
            jm_drawString_4__hUUUI(l_graphics, jm_getTitle_0(this), MultipleScrollSelectionHorizontalForm__uget_x(this), ji(MultipleScrollSelectionHorizontalForm__uget_y(this) - MultipleScrollSelectionHorizontalForm__uget_fontHeight(this)), 0)
            if (jexc != 0) {
    break
    }
            var l_item int64 = 0
            _ = l_item
            {
                var l_index int64 = l_start
            _ = l_index
                var jfirst_N77537 bool = true
_ = jfirst_N77537
                for {
                    if (!jfirst_N77537) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N77537 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                l_item = jm_get_1__hI(this, l_index)
                if (jexc != 0) {
    break
    }
                if jt(jb(l_dx >= jm_getMaxX_0(MultipleScrollSelectionHorizontalForm__uget_rectangle(this)))) {
                    if jt(MultipleScrollSelectionHorizontalForm__uget_logged(this)) {
                    } else {
                        MultipleScrollSelectionHorizontalForm__uset_logged(this, 1)
                        PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_86bebfe6af3a, "painting beyond maxx: ")), jm_getMaxX_0(MultipleScrollSelectionHorizontalForm__uget_rectangle(this)))), this, jgetf_PAINT(MultipleScrollSelectionHorizontalForm__uget_canvasStrings(this)))
                        if (jexc != 0) {
    break
    }
                    }
                }
                l_dx = jm_paint_5__hOIOII__xGraphics_int_ABCustomItem_int_int(MultipleScrollSelectionHorizontalForm__uget_multipleScrollSelectionHorizontalFormTypeItemIndexPaintable(this), l_graphics, l_index, l_item, l_dx, l_dy)
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            PreLogUtil__s_put_3__hSOS(jgetf_EXCEPTION(MultipleScrollSelectionHorizontalForm__uget_commonStrings(this)), this, jgetf_PAINT(MultipleScrollSelectionHorizontalForm__uget_canvasStrings(this)))
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_86bebfe6af3a int64 = 0

