// Generated Code Do Not Modify
// jpackage org.allbinary.media.graphics.geography.pathfinding

// jclass BasicGeographicMapExtractedPathCacheFactory extends BaseBasicArrayListCache
// jfield BasicGeographicMapExtractedPathCacheFactory maxConcurrentPaths maxPaths
var BasicGeographicMapExtractedPathCacheFactory__sinit int64 = 0
var BasicGeographicMapExtractedPathCacheFactory__sv_instance int64 = 0
func BasicGeographicMapExtractedPathCacheFactory__sget_instance() int64 {
    BasicGeographicMapExtractedPathCacheFactory__clinit()
    return BasicGeographicMapExtractedPathCacheFactory__sv_instance
    return 0
}
func BasicGeographicMapExtractedPathCacheFactory__sset_instance(v int64) int64 {
    BasicGeographicMapExtractedPathCacheFactory__clinit()
    BasicGeographicMapExtractedPathCacheFactory__sv_instance = v
    return v
    return 0
}
func BasicGeographicMapExtractedPathCacheFactory__clinit() int64 {
    if (BasicGeographicMapExtractedPathCacheFactory__sinit != 0) {
        return 0
    }
    BasicGeographicMapExtractedPathCacheFactory__sinit = 1
    BaseBasicArrayListCache__clinit()
    BasicGeographicMapExtractedPathCacheFactory__sv_instance = BasicGeographicMapExtractedPathCacheFactory__new_0()
    return 0
    return 0
}
func BasicGeographicMapExtractedPathCacheFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func BasicGeographicMapExtractedPathCacheFactory__s_getInstance_0() int64 {
    BasicGeographicMapExtractedPathCacheFactory__clinit()
        return BasicGeographicMapExtractedPathCacheFactory__sget_instance()
    return 0
    return 0
}
func BasicGeographicMapExtractedPathCacheFactory__init_0(this int64) int64 {
    BaseBasicArrayListCache__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicGeographicMapExtractedPathCacheFactory__initFields(this)
    return 0
    return 0
}
func BasicGeographicMapExtractedPathCacheFactory__new_0() int64 {
    BasicGeographicMapExtractedPathCacheFactory__clinit()
    var this int64 = jnew(jcid_BasicGeographicMapExtractedPathCacheFactory, jsize_BasicGeographicMapExtractedPathCacheFactory)
    _ = this
    BasicGeographicMapExtractedPathCacheFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicGeographicMapExtractedPathCacheFactory__m_init_2__pII(this int64, p_maxConcurrentPaths int64, p_maxPaths int64) int64 {
    var l_maxConcurrentPaths int64 = p_maxConcurrentPaths
    _ = l_maxConcurrentPaths
    var l_maxPaths int64 = p_maxPaths
    _ = l_maxPaths
        if jt(jb(l_maxConcurrentPaths != BasicGeographicMapExtractedPathCacheFactory__uget_maxConcurrentPaths(this))) {
            {
                var l_index int64 = l_maxConcurrentPaths
            _ = l_index
                var jfirst_N66590 bool = true
_ = jfirst_N66590
                for {
                    if (!jfirst_N66590) {
                        l_index = ji(l_index - 1)
                    }
                    jfirst_N66590 = false
                    if (!jt(jb(l_index >= BasicGeographicMapExtractedPathCacheFactory__uget_maxConcurrentPaths(this)))) {
                        break
                    }
                jm_add_1__hO__xBasicArrayListS(BasicGeographicMapExtractedPathCacheFactory__uget_list(this), BasicArrayListS__new_1(l_maxPaths))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    return 0
    }
            BasicGeographicMapExtractedPathCacheFactory__uset_maxConcurrentPaths(this, l_maxConcurrentPaths)
        }
        BasicGeographicMapExtractedPathCacheFactory__uset_maxPaths(this, l_maxPaths)
    return 0
    return 0
}
func BasicGeographicMapExtractedPathCacheFactory__m_getPath_0(this int64) int64 {
        if jt(jb(jm_size_0(BasicGeographicMapExtractedPathCacheFactory__uget_list(this)) > 0)) {
            return jm_removeAt_1__hI(BasicGeographicMapExtractedPathCacheFactory__uget_list(this), 0)
        } else {
            return BasicArrayListS__new_1(BasicGeographicMapExtractedPathCacheFactory__uget_maxPaths(this))
        }
    return 0
    return 0
}
func BasicGeographicMapExtractedPathCacheFactory__m_release_1__pO(this int64, p_list int64) int64 {
    var l_list int64 = p_list
    _ = l_list
        jm_clear_0(l_list)
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xBasicArrayList(BasicGeographicMapExtractedPathCacheFactory__uget_list(this), l_list)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

