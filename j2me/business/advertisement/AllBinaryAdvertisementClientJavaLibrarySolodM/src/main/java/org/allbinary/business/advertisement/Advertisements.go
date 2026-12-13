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
// jpackage org.allbinary.business.advertisement

// jclass Advertisements extends Object
// jfield Advertisements bannerList pageList myRandomFactory
var Advertisements__sinit int64 = 0
func Advertisements__clinit() int64 {
    if (Advertisements__sinit != 0) {
        return 0
    }
    Advertisements__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func Advertisements__initFields(this int64) int64 {
    Advertisements__uset_bannerList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    Advertisements__uset_pageList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    Advertisements__uset_myRandomFactory(this, MyRandomFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func Advertisements__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return Advertisements__initFields(this)
    return 0
}
func Advertisements__new_0() int64 {
    Advertisements__clinit()
    var this int64 = jnew(jcid_Advertisements, jsize_Advertisements)
    _ = this
    Advertisements__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func Advertisements__m_addPage_1__pO(this int64, p_advertisementProcessorInterface int64) int64 {
    var l_advertisementProcessorInterface int64 = p_advertisementProcessorInterface
    _ = l_advertisementProcessorInterface
        if jt(jnot(jm_contains_1__hO__xAdvertisementProcessorInterface(Advertisements__uget_pageList(this), l_advertisementProcessorInterface))) {
            jm_add_1__hO__xAdvertisementProcessorInterface(Advertisements__uget_pageList(this), l_advertisementProcessorInterface)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func Advertisements__m_startRandomPage_0(this int64) int64 {
        var l_size int64 = jm_size_0(Advertisements__uget_pageList(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_size > 0)) {
            var l_random int64 = jm_getAbsoluteNextInt_1__hI(Advertisements__uget_myRandomFactory(this), l_size)
            _ = l_random
            if (jexc != 0) {
    return 0
    }
            var l_advertisementProcessorInterface int64 = jr_aget(jgetf_objectArray(Advertisements__uget_pageList(this)), l_random)
            _ = l_advertisementProcessorInterface
            if (jexc != 0) {
    return 0
    }
            jm_start_0(l_advertisementProcessorInterface)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func Advertisements__m_processRandomPage_0(this int64) int64 {
        if jt(jm_isLocked_0(LockedUtil__s_getInstance_0())) {
            var l_size int64 = jm_size_0(Advertisements__uget_pageList(this))
            _ = l_size
            if (jexc != 0) {
    return 0
    }
            if jt(jb(l_size > 0)) {
                var l_random int64 = jm_getAbsoluteNextInt_1__hI(Advertisements__uget_myRandomFactory(this), l_size)
                _ = l_random
                if (jexc != 0) {
    return 0
    }
                var l_advertisementProcessorInterface int64 = jr_aget(jgetf_objectArray(Advertisements__uget_pageList(this)), l_random)
                _ = l_advertisementProcessorInterface
                if (jexc != 0) {
    return 0
    }
                jm_process_0(l_advertisementProcessorInterface)
                if (jexc != 0) {
    return 0
    }
            }
        }
    return 0
    return 0
}
func Advertisements__m_stopAllPage_0(this int64) int64 {
        {
            var l_index int64 = jm_size_0(Advertisements__uget_pageList(this))
        _ = l_index
            var jfirst_N67521 bool = true
_ = jfirst_N67521
            for {
                jfirst_N67521 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            var l_advertisementProcessorInterface int64 = jr_aget(jgetf_objectArray(Advertisements__uget_pageList(this)), l_index)
            _ = l_advertisementProcessorInterface
            if (jexc != 0) {
    break
    }
            jm_stop_0(l_advertisementProcessorInterface)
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
func Advertisements__m_addBanner_1__pO(this int64, p_advertisementProcessorInterface int64) int64 {
    var l_advertisementProcessorInterface int64 = p_advertisementProcessorInterface
    _ = l_advertisementProcessorInterface
        if jt(jnot(jm_contains_1__hO__xAdvertisementProcessorInterface(Advertisements__uget_bannerList(this), l_advertisementProcessorInterface))) {
            jm_add_1__hO__xAdvertisementProcessorInterface(Advertisements__uget_bannerList(this), l_advertisementProcessorInterface)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func Advertisements__m_startAll_0(this int64) int64 {
        {
            var l_index int64 = jm_size_0(Advertisements__uget_bannerList(this))
        _ = l_index
            var jfirst_N67835 bool = true
_ = jfirst_N67835
            for {
                jfirst_N67835 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            var l_advertisementProcessorInterface int64 = jr_aget(jgetf_objectArray(Advertisements__uget_bannerList(this)), l_index)
            _ = l_advertisementProcessorInterface
            if (jexc != 0) {
    break
    }
            jm_start_0(l_advertisementProcessorInterface)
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
func Advertisements__m_stopAllBanner_0(this int64) int64 {
        {
            var l_index int64 = jm_size_0(Advertisements__uget_bannerList(this))
        _ = l_index
            var jfirst_N68024 bool = true
_ = jfirst_N68024
            for {
                jfirst_N68024 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            var l_advertisementProcessorInterface int64 = jr_aget(jgetf_objectArray(Advertisements__uget_bannerList(this)), l_index)
            _ = l_advertisementProcessorInterface
            if (jexc != 0) {
    break
    }
            jm_stop_0(l_advertisementProcessorInterface)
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
func Advertisements__m_getBanner_1__pI(this int64, p_index int64) int64 {
    var l_index int64 = p_index
    _ = l_index
        var l_advertisementProcessorInterface int64 = jr_aget(jgetf_objectArray(Advertisements__uget_bannerList(this)), l_index)
        _ = l_advertisementProcessorInterface
        if (jexc != 0) {
    return 0
    }
        return l_advertisementProcessorInterface
    return 0
    return 0
}
func Advertisements__m_stopAll_0(this int64) int64 {
        jm_stopAllBanner_0(this)
        if (jexc != 0) {
    return 0
    }
        jm_stopAllPage_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

