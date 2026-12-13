// Generated Code Do Not Modify
// jpackage org.allbinary.layer

// jclass LayerManager extends Object
// jfield LayerManager logUtil commonStrings systemWrapper tsUtil layerManagerLogging list anyType
var LayerManager__sinit int64 = 0
func LayerManager__clinit() int64 {
    if (LayerManager__sinit != 0) {
        return 0
    }
    LayerManager__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func LayerManager__initFields(this int64) int64 {
    LayerManager__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    LayerManager__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    LayerManager__uset_systemWrapper(this, ABSystemWrapper__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    LayerManager__uset_tsUtil(this, TsUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    LayerManager__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    LayerManager__uset_anyType(this, SynchObject__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LayerManager__init_1(this int64, p_layerManagerLogging int64) int64 {
    var l_layerManagerLogging int64 = p_layerManagerLogging
    _ = l_layerManagerLogging
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    LayerManager__initFields(this)
        jm_putF_3__hSOS(LayerManager__uget_logUtil(this), jgetf_START(LayerManager__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(LayerManager__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        LayerManager__uset_layerManagerLogging(this, l_layerManagerLogging)
    return 0
    return 0
}
func LayerManager__new_1(p_layerManagerLogging int64) int64 {
    LayerManager__clinit()
    var this int64 = jnew(jcid_LayerManager, jsize_LayerManager)
    _ = this
    LayerManager__init_1(this, p_layerManagerLogging)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LayerManager__m_contains_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        return jm_contains_1__hO__xAllBinaryLayer(LayerManager__uget_list(this), l_layerInterface)
    return 0
    return 0
}
func LayerManager__m_update_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        var l_had int64 = jm_remove_1__hO__xAllBinaryLayer(LayerManager__uget_list(this), l_layerInterface)
        _ = l_had
        if (jexc != 0) {
    return 0
    }
        if jt(l_had) {
            var l_nextLayerInterface int64 = 0
            _ = l_nextLayerInterface
            var l_size int64 = jm_size_0(LayerManager__uget_list(this))
            _ = l_size
            if (jexc != 0) {
    return 0
    }
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N71528 bool = true
_ = jfirst_N71528
                for {
                    if (!jfirst_N71528) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N71528 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                l_nextLayerInterface = jm_get_1__hI(LayerManager__uget_list(this), l_index)
                if (jexc != 0) {
    break
    }
                if jt(jb(jm_getZP_0(l_layerInterface) > jm_getZP_0(l_nextLayerInterface))) {
                    jm_addAt_2__hIO__xint_AllBinaryLayer(LayerManager__uget_list(this), l_index, l_layerInterface)
                    if (jexc != 0) {
    break
    }
                    return 0
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hO__xAllBinaryLayer(LayerManager__uget_list(this), l_layerInterface)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func LayerManager__m_insert_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        var l_nextLayerInterface int64 = 0
        _ = l_nextLayerInterface
        var l_size int64 = jm_size_0(LayerManager__uget_list(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N71930 bool = true
_ = jfirst_N71930
            for {
                if (!jfirst_N71930) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N71930 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_nextLayerInterface = jm_get_1__hI(LayerManager__uget_list(this), l_index)
            if (jexc != 0) {
    break
    }
            if jt(jb(jm_getZP_0(l_layerInterface) > jm_getZP_0(l_nextLayerInterface))) {
                jm_appendAt_2__hOI__xAllBinaryLayer_int(this, l_layerInterface, l_index)
                if (jexc != 0) {
    break
    }
                return 0
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hO__xAllBinaryLayer(this, l_layerInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func LayerManager__m_append_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        jm_append_1__hO__xAllBinaryLayer(LayerManager__uget_layerManagerLogging(this), l_layerInterface)
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xAllBinaryLayer(LayerManager__uget_list(this), l_layerInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func LayerManager__m_appendAt_2__pOI(this int64, p_layerInterface int64, p_index int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_index int64 = p_index
    _ = l_index
        jm_appendAt_2__hOI__xAllBinaryLayer_int(LayerManager__uget_layerManagerLogging(this), l_layerInterface, l_index)
        if (jexc != 0) {
    return 0
    }
        jm_addAt_2__hIO__xint_AllBinaryLayer(LayerManager__uget_list(this), l_index, l_layerInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func LayerManager__m_remove_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        {
            jm_remove_1__hO__xAllBinaryLayer(LayerManager__uget_layerManagerLogging(this), l_layerInterface)
            if (jexc != 0) {
    return 0
    }
            var l_result int64 = jm_remove_1__hO__xAllBinaryLayer(LayerManager__uget_list(this), l_layerInterface)
            _ = l_result
            if (jexc != 0) {
    return 0
    }
            jm_removeResult_3__hOOZ(LayerManager__uget_layerManagerLogging(this), this, l_layerInterface, l_result)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func LayerManager__m_getLayerAt_1__pI(this int64, p_index int64) int64 {
    var l_index int64 = p_index
    _ = l_index
        return jr_aget(jgetf_objectArray(LayerManager__uget_list(this)), l_index)
    return 0
    return 0
}
func LayerManager__m_getSize_0(this int64) int64 {
        return jm_size_0(LayerManager__uget_list(this))
    return 0
    return 0
}
func LayerManager__m_cleanup_0(this int64) int64 {
        {
            jm_clear_0(LayerManager__uget_list(this))
            if (jexc != 0) {
    return 0
    }
            jm_clear_0(LayerManager__uget_layerManagerLogging(this))
            if (jexc != 0) {
    return 0
    }
            jm_gc_0(LayerManager__uget_tsUtil(this))
            if (jexc != 0) {
    return 0
    }
            jm_gc_0(LayerManager__uget_tsUtil(this))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func LayerManager__m_paint_3__pOII(this int64, p_g int64, p_x int64, p_y int64) int64 {
    var l_g int64 = p_g
    _ = l_g
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        {
            var l_comp int64 = 0
            _ = l_comp
            {
                var l_index int64 = jm_size_0(LayerManager__uget_list(this))
            _ = l_index
                var jfirst_N73101 bool = true
_ = jfirst_N73101
                for {
                    jfirst_N73101 = false
                    if (!jt(jb(jr_predec(&l_index) >= 0))) {
                        break
                    }
                l_comp = jr_aget(jgetf_objectArray(LayerManager__uget_list(this)), l_index)
                if (jexc != 0) {
    break
    }
                if jt(jb(jt(jb(l_comp != 0)) && jt(jm_isVisible_0(l_comp)))) {
                    jm_paint_1__hO__xGraphics(l_comp, l_g)
                    if (jexc != 0) {
    break
    }
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}

