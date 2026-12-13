// Generated Code Do Not Modify
// jpackage org.allbinary.logic.util.cache

// jclass CacheTypeFactory extends Object
// jfield CacheTypeFactory NO_CACHE CACHE SET CACHE_VECTOR
var CacheTypeFactory__sinit int64 = 0
var CacheTypeFactory__sv_instance int64 = 0
func CacheTypeFactory__sget_instance() int64 {
    CacheTypeFactory__clinit()
    return CacheTypeFactory__sv_instance
    return 0
}
func CacheTypeFactory__sset_instance(v int64) int64 {
    CacheTypeFactory__clinit()
    CacheTypeFactory__sv_instance = v
    return v
    return 0
}
func CacheTypeFactory__clinit() int64 {
    if (CacheTypeFactory__sinit != 0) {
        return 0
    }
    CacheTypeFactory__sinit = 1
    Object__clinit()
    CacheTypeFactory__sv_instance = CacheTypeFactory__new_0()
    return 0
    return 0
}
func CacheTypeFactory__initFields(this int64) int64 {
    CacheTypeFactory__uset_NO_CACHE(this, CacheType__new_2(jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    CacheTypeFactory__uset_CACHE(this, CacheType__new_2(jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    CacheTypeFactory__uset_SET(this, CacheType__new_2(jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), jr_literal(&jls_c2446676d089, "Set")))
    if (jexc != 0) {
        return 0
    }
    CacheTypeFactory__uset_CACHE_VECTOR(this, CacheType__new_2(jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CacheTypeFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return CacheTypeFactory__initFields(this)
    return 0
}
func CacheTypeFactory__new_0() int64 {
    CacheTypeFactory__clinit()
    var this int64 = jnew(jcid_CacheTypeFactory, jsize_CacheTypeFactory)
    _ = this
    CacheTypeFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CacheTypeFactory__s_getInstance_0() int64 {
    CacheTypeFactory__clinit()
        return CacheTypeFactory__sget_instance()
    return 0
    return 0
}
var jls_c2446676d089 int64 = 0

