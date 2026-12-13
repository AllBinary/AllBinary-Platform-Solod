// Generated Code Do Not Modify
// jpackage org.allbinary.graphics.form.item

// jclass ABCustomImageItem extends ABCustomItem
// jfield ABCustomImageItem yOffset
var ABCustomImageItem__sinit int64 = 0
func ABCustomImageItem__clinit() int64 {
    if (ABCustomImageItem__sinit != 0) {
        return 0
    }
    ABCustomImageItem__sinit = 1
    ABCustomItem__clinit()
    return 0
    return 0
}
func ABCustomImageItem__initFields(this int64) int64 {
    ABCustomImageItem__uset_yOffset(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ABCustomImageItem__init_6(this int64, p_label int64, p_image int64, p_layout int64, p_altText int64, p_basicColor int64, p_yOffset int64) int64 {
    var l_label int64 = p_label
    _ = l_label
    var l_image int64 = p_image
    _ = l_image
    var l_layout int64 = p_layout
    _ = l_layout
    var l_altText int64 = p_altText
    _ = l_altText
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
    var l_yOffset int64 = p_yOffset
    _ = l_yOffset
        ABCustomItem__init_3(this, l_label, l_basicColor, l_basicColor)
        if (jexc != 0) {
    return 0
    }
        ABCustomImageItem__initFields(this)
    return 0
    return 0
}
func ABCustomImageItem__new_6(p_label int64, p_image int64, p_layout int64, p_altText int64, p_basicColor int64, p_yOffset int64) int64 {
    ABCustomImageItem__clinit()
    var this int64 = jnew(jcid_ABCustomImageItem, jsize_ABCustomImageItem)
    _ = this
    ABCustomImageItem__init_6(this, p_label, p_image, p_layout, p_altText, p_basicColor, p_yOffset)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ABCustomImageItem__m_getImage_0(this int64) int64 {
        return NullImage__sget_NULL_IMAGE()
    return 0
    return 0
}

