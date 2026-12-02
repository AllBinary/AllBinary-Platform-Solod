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
// jpackage org.allbinary.input.automation.robot
// jclass InputRobotFactory extends Object
// jfield InputRobotFactory logUtil commonStrings hashtable helpSetListenerInterface
var InputRobotFactory__sinit int64 = 0
var InputRobotFactory__sv_inputRobotFactory int64 = 0
func InputRobotFactory__sget_inputRobotFactory() int64 {
	InputRobotFactory__clinit()
	return InputRobotFactory__sv_inputRobotFactory
	return 0
}
func InputRobotFactory__sset_inputRobotFactory(v int64) int64 {
	InputRobotFactory__clinit()
	InputRobotFactory__sv_inputRobotFactory = v
	return v
	return 0
}
func InputRobotFactory__clinit() int64 {
	if (InputRobotFactory__sinit != 0) {
		return 0
	}
	InputRobotFactory__sinit = 1
	Object__clinit()
	InputRobotFactory__sv_inputRobotFactory = InputRobotFactory__new_0()
	return 0
	return 0
}
func InputRobotFactory__initFields(this int64) int64 {
	InputRobotFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InputRobotFactory__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InputRobotFactory__uset_hashtable(this, jm_createHashtable_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputRobotFactory__s_getInstance_0() int64 {
	InputRobotFactory__clinit()
	return InputRobotFactory__sget_inputRobotFactory()
	return 0
	return 0
}
func InputRobotFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputRobotFactory__initFields(this)
	for {
		var l_graphenv int64 = GraphicsEnvironment__s_getLocalGraphicsEnvironment_0()
		_ = l_graphenv
		if (jexc != 0) {
			break
		}
		var l_screens int64 = jm_getScreenDevices_0(l_graphenv)
		_ = l_screens
		if (jexc != 0) {
			break
		}
		var l_inputRobotInterface int64 = 0
		_ = l_inputRobotInterface
		{
			var l_i int64 = 0
			_ = l_i
			var jfirst_N70404 bool = true
			_ = jfirst_N70404
			for {
				if (!jfirst_N70404) {
					l_i = ji((l_i + 1))
				}
				jfirst_N70404 = false
				if (!jt(jb((l_i < jr_alen(l_screens))))) {
					break
				}
				l_inputRobotInterface = InputRobot__new_1(jr_aget(l_screens, l_i))
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(InputRobotFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_0d71af6ea779, "Adding Robot: "), jm_getName_0(l_inputRobotInterface)), this, jr_literal(&jls_780aa13f1796, "getRobots"))
				if (jexc != 0) {
					break
				}
				jm_put_2__hSO(jm_get_0(this), jm_getName_0(l_inputRobotInterface), l_inputRobotInterface)
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSOS(InputRobotFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_6996e31e5fc5, "Number Of Robots: "), jr_strOfLong(jm_size_0(InputRobotFactory__uget_hashtable(this)))), this, jr_literal(&jls_780aa13f1796, "getRobots"))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_putF_3__hSOS(InputRobotFactory__uget_logUtil(this), jgetf_EXCEPTION(InputRobotFactory__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(InputRobotFactory__uget_commonStrings(this)))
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
func InputRobotFactory__new_0() int64 {
	InputRobotFactory__clinit()
	var this int64 = jnew(jcid_InputRobotFactory, jsize_InputRobotFactory)
	_ = this
	InputRobotFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputRobotFactory__m_addListener_1__pO(this int64, p_helpSetListenerInterface int64) int64 {
	var l_helpSetListenerInterface int64 = p_helpSetListenerInterface
	_ = l_helpSetListenerInterface
	InputRobotFactory__uset_helpSetListenerInterface(this, l_helpSetListenerInterface)
	return 0
	return 0
}
func InputRobotFactory__m_add_1__pO(this int64, p_inputRobotInterface int64) int64 {
	var l_inputRobotInterface int64 = p_inputRobotInterface
	_ = l_inputRobotInterface
	jm_putF_3__hSOS(InputRobotFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_8faf6122b2f0, "Adding InputRobotInterface: "), jm_getName_0(l_inputRobotInterface)), this, jr_literal(&jls_0ec62ae6e073, "add"))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSO(jm_get_0(this), jm_getName_0(l_inputRobotInterface), l_inputRobotInterface)
	if (jexc != 0) {
		return 0
	}
	var l_helpSet int64 = jm_getHelpSet_0(l_inputRobotInterface)
	_ = l_helpSet
	if (jexc != 0) {
		return 0
	}
	if jt(jb((InputRobotFactory__uget_helpSetListenerInterface(this) != 0))) {
		if jt(jb((l_helpSet != 0))) {
			if jt(jnot(JavaHelpSetNotifier__s_isNotified_1__hO(l_helpSet))) {
				var l_helpSetEvent int64 = HelpSetEvent__new_3(this, l_helpSet, HelpSetEvent__sget_HELPSET_ADDED())
				_ = l_helpSetEvent
				if (jexc != 0) {
					return 0
				}
				jm_helpSetAdded_1__hO(InputRobotFactory__uget_helpSetListenerInterface(this), l_helpSetEvent)
				if (jexc != 0) {
					return 0
				}
			}
		} else {
			jm_putF_3__hSOS(InputRobotFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_a1da7b088711, "Null HelpSet For: "), jm_getName_0(l_inputRobotInterface)), this, jr_literal(&jls_0ec62ae6e073, "add"))
			if (jexc != 0) {
				return 0
			}
		}
	} else {
		jm_putF_3__hSOS(InputRobotFactory__uget_logUtil(this), jr_literal(&jls_1e6ef90619cd, "No HelpSet Listener"), this, jr_literal(&jls_0ec62ae6e073, "add"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func InputRobotFactory__m_loadLibraries_0(this int64) int64 {
	var l_set int64 = jm_keySet_0(jm_get_0(this))
	_ = l_set
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(InputRobotFactory__uget_logUtil(this), jr_literal(&jls_453580dbb590, "Loading Libraries"), this, jr_literal(&jls_4c453b48cbf3, "loadLibraries"))
	if (jexc != 0) {
		return 0
	}
	var l_nameArray int64 = jm_toArray_0(l_set)
	_ = l_nameArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_nameArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71653 bool = true
		_ = jfirst_N71653
		for {
			if (!jfirst_N71653) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71653 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_inputRobotInterface int64 = jm_get_1__hO(InputRobotFactory__s_getInstance_0(), jr_aget(l_nameArray, l_index))
			_ = l_inputRobotInterface
			if (jexc != 0) {
				break
			}
			InputRobotFactory__s_loadLibrary_1__hO(l_inputRobotInterface)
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
func InputRobotFactory__s_loadLibraries_1__pO(p_collection int64) int64 {
	InputRobotFactory__clinit()
	var l_collection int64 = p_collection
	_ = l_collection
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSSS(l_logUtil, jr_literal(&jls_453580dbb590, "Loading Libraries"), jr_literal(&jls_267b9653244f, "InputRobotFactory"), jr_literal(&jls_4c453b48cbf3, "loadLibraries"))
	if (jexc != 0) {
		return 0
	}
	var l_iterator int64 = jm_iterator_0(l_collection)
	_ = l_iterator
	if (jexc != 0) {
		return 0
	}
	for jt(jm_hasNext_0(l_iterator)) {
		InputRobotFactory__s_loadLibrary_1__hO(jm_next_0(l_iterator))
		if (jexc != 0) {
			break
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputRobotFactory__s_loadLibrary_1__pO(p_inputRobotInterface int64) int64 {
	InputRobotFactory__clinit()
	var l_inputRobotInterface int64 = p_inputRobotInterface
	_ = l_inputRobotInterface
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	if jt(InterfaceUtil__s_isImplemented_2__hUO(jr_literal(&jls_b9f25d01d5a5, "SecuredNativeLibraryInterface"), l_inputRobotInterface)) {
		jm_putF_3__hSSS(l_logUtil, jr_concat(jr_literal(&jls_b405ffacdd2a, "Loading Library: "), jm_getName_0(l_inputRobotInterface)), jr_literal(&jls_267b9653244f, "InputRobotFactory"), jr_literal(&jls_4c453b48cbf3, "loadLibraries"))
		if (jexc != 0) {
			return 0
		}
		var l_securedNativeLibraryInterface int64 = l_inputRobotInterface
		_ = l_securedNativeLibraryInterface
		jm_load_0(l_securedNativeLibraryInterface)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func InputRobotFactory__m_unloadLibraries_0(this int64) int64 {
	jm_putF_3__hSOS(InputRobotFactory__uget_logUtil(this), jr_literal(&jls_cbe4cd079158, "Unloading Libraries"), this, jr_literal(&jls_054832ce42b7, "unloadLibraries"))
	if (jexc != 0) {
		return 0
	}
	var l_set int64 = jm_keySet_0(jm_get_0(this))
	_ = l_set
	if (jexc != 0) {
		return 0
	}
	var l_inputRobotInterface int64 = 0
	_ = l_inputRobotInterface
	var l_inputRobotArray int64 = jm_toArray_0(l_set)
	_ = l_inputRobotArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_inputRobotArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72668 bool = true
		_ = jfirst_N72668
		for {
			if (!jfirst_N72668) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72668 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_inputRobotInterface = jm_get_1__hO(this, jr_aget(l_inputRobotArray, l_index))
			if (jexc != 0) {
				break
			}
			if jt(InterfaceUtil__s_isImplemented_2__hUO(jr_literal(&jls_b9f25d01d5a5, "SecuredNativeLibraryInterface"), l_inputRobotInterface)) {
				jm_putF_3__hSOS(InputRobotFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_7bc35cd5c104, "Unloading Library: "), jm_getName_0(l_inputRobotInterface)), this, jr_literal(&jls_054832ce42b7, "unloadLibraries"))
				if (jexc != 0) {
					break
				}
				var l_securedNativeLibraryInterface int64 = l_inputRobotInterface
				_ = l_securedNativeLibraryInterface
				jm_unload_0(l_securedNativeLibraryInterface)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputRobotFactory__m_get_0(this int64) int64 {
	return InputRobotFactory__uget_hashtable(this)
	return 0
	return 0
}
func InputRobotFactory__m_get_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	jm_putF_3__hSOS(InputRobotFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_a5a39808847b, "Getting Robot: "), l_name), this, jr_literal(&jls_780aa13f1796, "getRobots"))
	if (jexc != 0) {
		return 0
	}
	return jm_get_1__hS(InputRobotFactory__uget_hashtable(this), l_name)
	return 0
	return 0
}
var jls_0d71af6ea779 int64 = 0
var jls_780aa13f1796 int64 = 0
var jls_6996e31e5fc5 int64 = 0
var jls_8faf6122b2f0 int64 = 0
var jls_0ec62ae6e073 int64 = 0
var jls_a1da7b088711 int64 = 0
var jls_1e6ef90619cd int64 = 0
var jls_453580dbb590 int64 = 0
var jls_4c453b48cbf3 int64 = 0
var jls_267b9653244f int64 = 0
var jls_b9f25d01d5a5 int64 = 0
var jls_b405ffacdd2a int64 = 0
var jls_cbe4cd079158 int64 = 0
var jls_054832ce42b7 int64 = 0
var jls_7bc35cd5c104 int64 = 0
var jls_a5a39808847b int64 = 0

