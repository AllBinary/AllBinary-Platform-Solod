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
// jpackage org.allbinary.logic.system.loader
// jclass AbeClassLoader extends ClassLoader
// jfield AbeClassLoader logUtil abCryptUtil LOAD_CLASS ENCRYPTED_EXTENSION key
var AbeClassLoader__sinit int64 = 0
var AbeClassLoader__sv_classes int64 = 0
func AbeClassLoader__sget_classes() int64 {
	AbeClassLoader__clinit()
	return AbeClassLoader__sv_classes
	return 0
}
func AbeClassLoader__sset_classes(v int64) int64 {
	AbeClassLoader__clinit()
	AbeClassLoader__sv_classes = v
	return v
	return 0
}
var AbeClassLoader__sv_PATH int64 = 0
func AbeClassLoader__sget_PATH() int64 {
	AbeClassLoader__clinit()
	return AbeClassLoader__sv_PATH
	return 0
}
func AbeClassLoader__sset_PATH(v int64) int64 {
	AbeClassLoader__clinit()
	AbeClassLoader__sv_PATH = v
	return v
	return 0
}
func AbeClassLoader__clinit() int64 {
	if (AbeClassLoader__sinit != 0) {
		return 0
	}
	AbeClassLoader__sinit = 1
	ClassLoader__clinit()
	AbeClassLoader__sv_classes = jm_createHashMap_0(StdUtil__s_getInstance_0())
	return 0
	return 0
}
func AbeClassLoader__initFields(this int64) int64 {
	AbeClassLoader__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AbeClassLoader__uset_abCryptUtil(this, AbCryptUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AbeClassLoader__uset_LOAD_CLASS(this, jr_literal(&jls_ab8ee034d99c, "loadClass"))
	if (jexc != 0) {
		return 0
	}
	AbeClassLoader__uset_ENCRYPTED_EXTENSION(this, jr_concat(jgetf_EXTENSION_SEP(AbPathData__s_getInstance_0()), jr_literal(&jls_ebd9f4c7b06c, "abc")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbeClassLoader__init_2(this int64, p_parent int64, p_key int64) int64 {
	var l_parent int64 = p_parent
	_ = l_parent
	var l_key int64 = p_key
	_ = l_key
	ClassLoader__init_1(this, l_parent)
	if (jexc != 0) {
		return 0
	}
	AbeClassLoader__initFields(this)
	AbeClassLoader__uset_key(this, l_key)
	AbeClassLoader__sset_PATH(jr_concat(URLGLOBALS__s_getWebappPath_0(), jr_literal(&jls_fb042200f0a4, "WEB-INF/classes/")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbeClassLoader__new_2(p_parent int64, p_key int64) int64 {
	AbeClassLoader__clinit()
	var this int64 = jnew(jcid_AbeClassLoader, jsize_AbeClassLoader)
	_ = this
	AbeClassLoader__init_2(this, p_parent, p_key)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AbeClassLoader__m_findLoadedClass1_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	return jm_get_1__hS(AbeClassLoader__sget_classes(), l_name)
	return 0
	return 0
}
func AbeClassLoader__m_loadClass_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	return jm_loadClass_2__hSZ(this, l_name, 0)
	return 0
	return 0
}
func AbeClassLoader__m_loadClass_2__pSZ(this int64, p_name int64, p_resolve int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_resolve int64 = p_resolve
	_ = l_resolve
	var l_loadedWith int64 = jr_literal(&jls_b2b399b4478c, "findLoadedClass1")
	_ = l_loadedWith
	var l_logBuffer int64 = LogBuffer__new_0()
	_ = l_logBuffer
	if (jexc != 0) {
		return 0
	}
	for {
		var l_myClass int64 = jm_findLoadedClass1_1__hS(this, l_name)
		_ = l_myClass
		if (jexc != 0) {
			break
		}
		if jt(jb((l_myClass == 0))) {
			for {
				l_loadedWith = jr_literal(&jls_f43ec72f3317, "super.loadClass")
				var l_normalClass int64 = ClassLoader__m_loadClass_2__hSZ(this, l_name, l_resolve)
				_ = l_normalClass
				if (jexc != 0) {
					break
				}
				if jt(jb((l_normalClass != 0))) {
					return l_normalClass
				}
				break
			}
			if ((jexc != 0) && (jr_catch(jcid_ClassNotFoundException))) {
				var l_e int64 = jexc
				_ = l_e
				jexc = 0
				jm_add_1__hU(l_logBuffer, LogFactory__s_getInstance_4__hSOSU(jr_concat(jr_concat(jr_concat(jr_literal(&jls_0d628db6993d, "Failed to Load Class: "), l_name), jr_literal(&jls_c933bce9120e, "\x0awith: ")), l_loadedWith), this, AbeClassLoader__uget_LOAD_CLASS(this), l_e))
				if (jexc != 0) {
					break
				}
			} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
				var l_e int64 = jexc
				_ = l_e
				jexc = 0
				jm_add_1__hU(l_logBuffer, LogFactory__s_getInstance_4__hSOSU(jr_concat(jr_concat(jr_concat(jr_literal(&jls_0d628db6993d, "Failed to Load Class: "), l_name), jr_literal(&jls_c933bce9120e, "\x0awith: ")), l_loadedWith), this, AbeClassLoader__uget_LOAD_CLASS(this), l_e))
				if (jexc != 0) {
					break
				}
			} else if ((jexc != 0) && (jr_catch(jcid_NoClassDefFoundError))) {
				var l_e int64 = jexc
				_ = l_e
				jexc = 0
				jm_add_1__hU(l_logBuffer, LogFactory__s_getInstanceF_3__hSOS(jr_concat(jr_concat(jr_concat(jr_literal(&jls_86c1d1a2b72c, "NoClassDefFoundError Failed Loaded Class: "), l_name), jr_literal(&jls_c933bce9120e, "\x0awith: ")), l_loadedWith), this, AbeClassLoader__uget_LOAD_CLASS(this)))
				if (jexc != 0) {
					break
				}
			}
			if (jexc != 0) {
				break
			}
			var l_classBytes int64 = jm_loadClassBytesFromFile_1__hS(this, l_name)
			_ = l_classBytes
			if (jexc != 0) {
				break
			}
			if jt(jb((l_classBytes == 0))) {
				jthrow(ClassNotFoundException__new_1(jr_concat(jr_concat(jr_concat(jr_literal(&jls_6d536ffbcda4, "My Bytes not loaded for: "), l_name), jr_literal(&jls_c933bce9120e, "\x0awith: ")), jr_literal(&jls_db2eefe60872, "loadClassBytes"))))
				if (jexc != 0) {
					break
				}
			}
			l_myClass = AbeClassLoader__u_defineClass_4__hSAII(this, l_name, l_classBytes, 0, jr_alen(l_classBytes))
			if (jexc != 0) {
				break
			}
			if jt(jb((l_myClass == 0))) {
				jthrow(ClassNotFoundException__new_1(jr_concat(jr_concat(jr_concat(jr_literal(&jls_8f6a853ab1ed, "My Class Not Defineable for: "), l_name), jr_literal(&jls_c933bce9120e, "\x0awith: ")), jr_literal(&jls_db2eefe60872, "loadClassBytes"))))
				if (jexc != 0) {
					break
				}
			}
			jm_put_2__hSO(AbeClassLoader__sget_classes(), l_name, l_myClass)
			if (jexc != 0) {
				break
			}
		} else {
			jm_add_1__hU(l_logBuffer, LogFactory__s_getInstanceF_3__hSOS(jr_concat(jr_concat(jr_concat(jr_literal(&jls_e879e6377ae7, "Already Loaded: "), l_name), jr_literal(&jls_c933bce9120e, "\x0awith: ")), l_loadedWith), this, AbeClassLoader__uget_LOAD_CLASS(this)))
			if (jexc != 0) {
				break
			}
		}
		AbeClassLoader__u_resolveClass_1__hO(this, l_myClass)
		if (jexc != 0) {
			break
		}
		return l_myClass
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_logAll_0(l_logBuffer)
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(AbeClassLoader__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_447629513473, "Failure loading: "), l_name), jr_literal(&jls_c933bce9120e, "\x0awith: ")), l_loadedWith), this, AbeClassLoader__uget_LOAD_CLASS(this), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbeClassLoader__m_loadClassBytesFromFile_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_in int64 = 0
	_ = l_in
	var l_cname int64 = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
	_ = l_cname
	if (jexc != 0) {
		return 0
	}
	for {
		l_cname = jr_concat(jr_concat(AbeClassLoader__sget_PATH(), String__m_replaceChar_2(l_name, 46, jgetf_SEPARATORCHAR(AbPathData__s_getInstance_0()))), AbeClassLoader__uget_ENCRYPTED_EXTENSION(this))
		if (jexc != 0) {
			break
		}
		l_in = FileInputStream__new_1(l_cname)
		if (jexc != 0) {
			break
		}
		var l_decrypted int64 = jm_decrypt_2__hOS(AbeClassLoader__uget_abCryptUtil(this), l_in, AbeClassLoader__uget_key(this))
		_ = l_decrypted
		if (jexc != 0) {
			break
		}
		return l_decrypted
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_IOException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSSSU(AbeClassLoader__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_5fde8919a5b8, "(Before LogBuffer Output) Failure loading Encrypted: "), l_name), jr_literal(&jls_994819fd560f, " File: ")), l_cname), jr_literal(&jls_d454c3ab7f6c, "AbeClassLoader"), jr_literal(&jls_db2eefe60872, "loadClassBytes"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jm_close_1__hO(StreamUtil__s_getInstance_0(), l_in)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_loadedWith int64 = jr_literal(&jls_db2eefe60872, "loadClassBytes")
		_ = l_loadedWith
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AbeClassLoader__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_96b4a564a2b7, "(Before LogBuffer Output) Failed to Loaded Class: "), l_name), jr_literal(&jls_994819fd560f, " File: ")), l_cname), jr_literal(&jls_c933bce9120e, "\x0awith: ")), l_loadedWith), this, jr_literal(&jls_db2eefe60872, "loadClassBytes"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	} else if ((jexc != 0) && (jr_catch(jcid_NoClassDefFoundError))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_loadedWith int64 = jr_literal(&jls_db2eefe60872, "loadClassBytes")
		_ = l_loadedWith
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AbeClassLoader__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_38af0a013d1e, "(Before LogBuffer Output) NoClassDefFoundError Failed Loaded Class: "), l_name), jr_literal(&jls_994819fd560f, " File: ")), l_cname), jr_literal(&jls_c933bce9120e, "\x0awith: ")), l_loadedWith), this, jr_literal(&jls_db2eefe60872, "loadClassBytes"))
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func AbeClassLoader__m_oldLoadClass_2__pSZ(this int64, p_name int64, p_resolve int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_resolve int64 = p_resolve
	_ = l_resolve
	var l_loadedWith int64 = jr_literal(&jls_b2b399b4478c, "findLoadedClass1")
	_ = l_loadedWith
	for {
		var l_myClass int64 = jm_findLoadedClass1_1__hS(this, l_name)
		_ = l_myClass
		if (jexc != 0) {
			break
		}
		if jt(jb((l_myClass == 0))) {
			for {
				l_loadedWith = jr_literal(&jls_f43ec72f3317, "super.loadClass")
				var l_normalClass int64 = ClassLoader__m_loadClass_2__hSZ(this, l_name, l_resolve)
				_ = l_normalClass
				if (jexc != 0) {
					break
				}
				if jt(jb((l_normalClass != 0))) {
					return l_normalClass
				}
				break
			}
			if ((jexc != 0) && (jr_catch(jcid_ClassNotFoundException))) {
				var l_e int64 = jexc
				_ = l_e
				jexc = 0
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LOADER(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(AbeClassLoader__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_a0844ada0fc1, "Failed Loaded Class: "), l_name), jr_literal(&jls_0bb3e1b15cdd, " with: ")), l_loadedWith), this, AbeClassLoader__uget_LOAD_CLASS(this))
					if (jexc != 0) {
						break
					}
				}
			} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
				var l_e int64 = jexc
				_ = l_e
				jexc = 0
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LOADER(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(AbeClassLoader__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_a0844ada0fc1, "Failed Loaded Class: "), l_name), jr_literal(&jls_0bb3e1b15cdd, " with: ")), l_loadedWith), this, AbeClassLoader__uget_LOAD_CLASS(this))
					if (jexc != 0) {
						break
					}
				}
			} else if ((jexc != 0) && (jr_catch(jcid_NoClassDefFoundError))) {
				var l_e int64 = jexc
				_ = l_e
				jexc = 0
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LOADER(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(AbeClassLoader__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_a0844ada0fc1, "Failed Loaded Class: "), l_name), jr_literal(&jls_0bb3e1b15cdd, " with: ")), l_loadedWith), this, AbeClassLoader__uget_LOAD_CLASS(this))
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
			l_loadedWith = jr_literal(&jls_db2eefe60872, "loadClassBytes")
			var l_classBytes int64 = jm_loadClassBytesFromFile_1__hS(this, l_name)
			_ = l_classBytes
			if (jexc != 0) {
				break
			}
			if jt(jb((l_classBytes == 0))) {
				jthrow(ClassNotFoundException__new_1(jr_concat(jr_literal(&jls_34f27c4eaf38, "Bytes not loaded for: "), l_name)))
				if (jexc != 0) {
					break
				}
			}
			l_myClass = AbeClassLoader__u_defineClass_4__hSAII(this, l_name, l_classBytes, 0, jr_alen(l_classBytes))
			if (jexc != 0) {
				break
			}
			if jt(jb((l_myClass == 0))) {
				jthrow(ClassNotFoundException__new_1(jr_concat(jr_literal(&jls_7e065850f1e7, "Class Not Defineable for: "), l_name)))
				if (jexc != 0) {
					break
				}
			}
			jm_put_2__hSO(AbeClassLoader__sget_classes(), l_name, l_myClass)
			if (jexc != 0) {
				break
			}
		} else {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LOADER(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(AbeClassLoader__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_e879e6377ae7, "Already Loaded: "), l_name), jr_literal(&jls_0bb3e1b15cdd, " with: ")), l_loadedWith), this, AbeClassLoader__uget_LOAD_CLASS(this))
				if (jexc != 0) {
					break
				}
			}
		}
		AbeClassLoader__u_resolveClass_1__hO(this, l_myClass)
		if (jexc != 0) {
			break
		}
		return l_myClass
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSSSU(AbeClassLoader__uget_logUtil(this), jr_concat(jr_literal(&jls_447629513473, "Failure loading: "), l_name), jr_literal(&jls_d454c3ab7f6c, "AbeClassLoader"), AbeClassLoader__uget_LOAD_CLASS(this), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_ab8ee034d99c int64 = 0
var jls_ebd9f4c7b06c int64 = 0
var jls_fb042200f0a4 int64 = 0
var jls_b2b399b4478c int64 = 0
var jls_f43ec72f3317 int64 = 0
var jls_0d628db6993d int64 = 0
var jls_c933bce9120e int64 = 0
var jls_86c1d1a2b72c int64 = 0
var jls_6d536ffbcda4 int64 = 0
var jls_db2eefe60872 int64 = 0
var jls_8f6a853ab1ed int64 = 0
var jls_e879e6377ae7 int64 = 0
var jls_447629513473 int64 = 0
var jls_5fde8919a5b8 int64 = 0
var jls_994819fd560f int64 = 0
var jls_d454c3ab7f6c int64 = 0
var jls_96b4a564a2b7 int64 = 0
var jls_38af0a013d1e int64 = 0
var jls_a0844ada0fc1 int64 = 0
var jls_0bb3e1b15cdd int64 = 0
var jls_34f27c4eaf38 int64 = 0
var jls_7e065850f1e7 int64 = 0

