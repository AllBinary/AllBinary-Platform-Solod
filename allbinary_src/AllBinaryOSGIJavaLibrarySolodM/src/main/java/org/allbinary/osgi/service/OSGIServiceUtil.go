//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.osgi.service
// jclass OSGIServiceUtil extends Object
// jfield OSGIServiceUtil logUtil
var OSGIServiceUtil__sinit int64 = 0
var OSGIServiceUtil__sv_instance int64 = 0
func OSGIServiceUtil__sget_instance() int64 {
	OSGIServiceUtil__clinit()
	return OSGIServiceUtil__sv_instance
	return 0
}
func OSGIServiceUtil__sset_instance(v int64) int64 {
	OSGIServiceUtil__clinit()
	OSGIServiceUtil__sv_instance = v
	return v
	return 0
}
func OSGIServiceUtil__clinit() int64 {
	if (OSGIServiceUtil__sinit != 0) {
		return 0
	}
	OSGIServiceUtil__sinit = 1
	Object__clinit()
	OSGIServiceUtil__sv_instance = OSGIServiceUtil__new_0()
	return 0
	return 0
}
func OSGIServiceUtil__initFields(this int64) int64 {
	OSGIServiceUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OSGIServiceUtil__s_getInstance_0() int64 {
	OSGIServiceUtil__clinit()
	return OSGIServiceUtil__sget_instance()
	return 0
	return 0
}
func OSGIServiceUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OSGIServiceUtil__initFields(this)
	return 0
	return 0
}
func OSGIServiceUtil__new_0() int64 {
	OSGIServiceUtil__clinit()
	var this int64 = jnew(jcid_OSGIServiceUtil, jsize_OSGIServiceUtil)
	_ = this
	OSGIServiceUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OSGIServiceUtil__m_getServicesObjectVector_2__pOA(this int64, p_bundleContext int64, p_serviceReferences int64) int64 {
	var l_bundleContext int64 = p_bundleContext
	_ = l_bundleContext
	var l_serviceReferences int64 = p_serviceReferences
	_ = l_serviceReferences
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_serviceReferences != 0))) {
		var l_size int64 = jr_alen(l_serviceReferences)
		_ = l_size
		jm_putF_3__hSOS(OSGIServiceUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_4b5fd29f7895, "Service References: "), jr_strOfLong(l_size)), this, jr_literal(&jls_7ee03b31121a, "getServicesObjectVector"))
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N68816 bool = true
			_ = jfirst_N68816
			for {
				if (!jfirst_N68816) {
					l_index = ji((l_index + 1))
				}
				jfirst_N68816 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_serviceReference int64 = jr_aget(l_serviceReferences, l_index)
				_ = l_serviceReference
				if (jexc != 0) {
					break
				}
				if jt(jb((l_serviceReference != 0))) {
					var l_osgiServiceInterface int64 = jm_getService_1__hO(l_bundleContext, l_serviceReference)
					_ = l_osgiServiceInterface
					if (jexc != 0) {
						break
					}
					if jt(jb((l_osgiServiceInterface == 0))) {
						jthrow(Exception__new_1(jr_literal(&jls_07b3c027ff99, "No Service For Reference")))
						if (jexc != 0) {
							break
						}
					}
					jm_add_1__hO(l_vector, l_osgiServiceInterface)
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
	return l_vector
	return 0
	return 0
}
var jls_4b5fd29f7895 int64 = 0
var jls_7ee03b31121a int64 = 0
var jls_07b3c027ff99 int64 = 0

