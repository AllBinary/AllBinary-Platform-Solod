// Generated Code Do Not Modify
// jpackage org.allbinary.graphics.form.item

// jclass ABCustomGaugeItem extends ABCustomItem
var ABCustomGaugeItem__sinit int64 = 0
var ABCustomGaugeItem__sv_NULL_GAUGE_ITEM int64 = 0
func ABCustomGaugeItem__sget_NULL_GAUGE_ITEM() int64 {
    ABCustomGaugeItem__clinit()
    return ABCustomGaugeItem__sv_NULL_GAUGE_ITEM
    return 0
}
func ABCustomGaugeItem__sset_NULL_GAUGE_ITEM(v int64) int64 {
    ABCustomGaugeItem__clinit()
    ABCustomGaugeItem__sv_NULL_GAUGE_ITEM = v
    return v
    return 0
}
func ABCustomGaugeItem__clinit() int64 {
    if (ABCustomGaugeItem__sinit != 0) {
        return 0
    }
    ABCustomGaugeItem__sinit = 1
    ABCustomItem__clinit()
    ABCustomGaugeItem__sv_NULL_GAUGE_ITEM = ABCustomGaugeItem__new_5(jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), 1, 0, jgetf_BLACK(BasicColorFactory__s_getInstance_0()), jgetf_WHITE(BasicColorFactory__s_getInstance_0()))
    return 0
    return 0
}
func ABCustomGaugeItem__initFields(this int64) int64 {
    return 0
    return 0
}
func ABCustomGaugeItem__init_5(this int64, p_label int64, p_maxValue int64, p_initialValue int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    var l_label int64 = p_label
    _ = l_label
    var l_maxValue int64 = p_maxValue
    _ = l_maxValue
    var l_initialValue int64 = p_initialValue
    _ = l_initialValue
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        ABCustomItem__init_3(this, l_label, l_backgroundBasicColor, l_foregroundBasicColor)
        if (jexc != 0) {
    return 0
    }
        ABCustomGaugeItem__initFields(this)
    return 0
    return 0
}
func ABCustomGaugeItem__new_5(p_label int64, p_maxValue int64, p_initialValue int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    ABCustomGaugeItem__clinit()
    var this int64 = jnew(jcid_ABCustomGaugeItem, jsize_ABCustomGaugeItem)
    _ = this
    ABCustomGaugeItem__init_5(this, p_label, p_maxValue, p_initialValue, p_backgroundBasicColor, p_foregroundBasicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

