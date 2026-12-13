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
// jpackage org.allbinary.business.user.role

// jclass BasicUserRoleFactory extends Object
// jfield BasicUserRoleFactory INACTIVITYTIMEOUT CUSTOMERTIMEOUT CUSTOMERMAXSESSIONTIME MAXSESSIONTIME INSTALLER ADMINISTRATOR CUSTOMER SUBSCRIBERCUSTOMER WHOLESALECUSTOMER STOREMANAGER PRODUCTMANAGER CUSTOMERMANAGER PAYMENTMANAGER ORDERMANAGER WEBMANAGER REVIEWER SHIPPING ADJUSTER WORKFLOWEDITOR WIZARD VIEWEDITOR
var BasicUserRoleFactory__sinit int64 = 0
var BasicUserRoleFactory__sv_instance int64 = 0
func BasicUserRoleFactory__sget_instance() int64 {
    BasicUserRoleFactory__clinit()
    return BasicUserRoleFactory__sv_instance
    return 0
}
func BasicUserRoleFactory__sset_instance(v int64) int64 {
    BasicUserRoleFactory__clinit()
    BasicUserRoleFactory__sv_instance = v
    return v
    return 0
}
func BasicUserRoleFactory__clinit() int64 {
    if (BasicUserRoleFactory__sinit != 0) {
        return 0
    }
    BasicUserRoleFactory__sinit = 1
    Object__clinit()
    BasicUserRoleFactory__sv_instance = BasicUserRoleFactory__new_0()
    return 0
    return 0
}
func BasicUserRoleFactory__initFields(this int64) int64 {
    BasicUserRoleFactory__uset_INACTIVITYTIMEOUT(this, 360000000)
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_CUSTOMERTIMEOUT(this, 360000000)
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_CUSTOMERMAXSESSIONTIME(this, 360000000)
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_MAXSESSIONTIME(this, 360000000)
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_INSTALLER(this, BasicUserRole__new_4(jr_literal(&jls_24e8961debfd, "Installer"), 16, BasicUserRoleFactory__uget_MAXSESSIONTIME(this), BasicUserRoleFactory__uget_INACTIVITYTIMEOUT(this)))
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_ADMINISTRATOR(this, BasicUserRole__new_4(jr_literal(&jls_1a77dfdd4b82, "Administrator"), 0, BasicUserRoleFactory__uget_MAXSESSIONTIME(this), BasicUserRoleFactory__uget_INACTIVITYTIMEOUT(this)))
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_CUSTOMER(this, BasicUserRole__new_5(jr_literal(&jls_c46c27f80ec3, "CustomerUser"), jr_literal(&jls_771524e35180, "Customer User"), 1, BasicUserRoleFactory__uget_CUSTOMERTIMEOUT(this), BasicUserRoleFactory__uget_CUSTOMERMAXSESSIONTIME(this)))
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_SUBSCRIBERCUSTOMER(this, BasicUserRole__new_5(jr_literal(&jls_2d75ead2c87f, "SubscriberUser"), jr_literal(&jls_a49968c2982b, "Subscriber User"), 2, BasicUserRoleFactory__uget_CUSTOMERTIMEOUT(this), BasicUserRoleFactory__uget_CUSTOMERMAXSESSIONTIME(this)))
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_WHOLESALECUSTOMER(this, BasicUserRole__new_5(jr_literal(&jls_0eeb819bc721, "WholesaleUser"), jr_literal(&jls_6d3a9360fc8c, "Wholesale User"), 3, BasicUserRoleFactory__uget_CUSTOMERTIMEOUT(this), BasicUserRoleFactory__uget_CUSTOMERMAXSESSIONTIME(this)))
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_STOREMANAGER(this, BasicUserRole__new_5(jr_literal(&jls_ebc1e1416085, "StoreManager"), jr_literal(&jls_88e44cde2954, "Store Manager"), 4, BasicUserRoleFactory__uget_MAXSESSIONTIME(this), BasicUserRoleFactory__uget_INACTIVITYTIMEOUT(this)))
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_PRODUCTMANAGER(this, BasicUserRole__new_5(jr_literal(&jls_01b461a856ff, "ProductManager"), jr_literal(&jls_1e4d5131bd7d, "Product Manager"), 5, BasicUserRoleFactory__uget_MAXSESSIONTIME(this), BasicUserRoleFactory__uget_INACTIVITYTIMEOUT(this)))
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_CUSTOMERMANAGER(this, BasicUserRole__new_5(jr_literal(&jls_13742f6baeca, "UserManager"), jr_literal(&jls_60629daa3e89, "User Manager"), 6, BasicUserRoleFactory__uget_MAXSESSIONTIME(this), BasicUserRoleFactory__uget_INACTIVITYTIMEOUT(this)))
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_PAYMENTMANAGER(this, BasicUserRole__new_5(jr_literal(&jls_f485e5b6666b, "PaymentManager"), jr_literal(&jls_6c90068d9806, "Payment Manager"), 7, BasicUserRoleFactory__uget_MAXSESSIONTIME(this), BasicUserRoleFactory__uget_INACTIVITYTIMEOUT(this)))
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_ORDERMANAGER(this, BasicUserRole__new_5(jr_literal(&jls_75e285ca146b, "OrderManager"), jr_literal(&jls_013e42f9c945, "Order Manager"), 8, BasicUserRoleFactory__uget_MAXSESSIONTIME(this), BasicUserRoleFactory__uget_INACTIVITYTIMEOUT(this)))
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_WEBMANAGER(this, BasicUserRole__new_5(jr_literal(&jls_321574b45e99, "WebManager"), jr_literal(&jls_e204842523c5, "Web Manager"), 9, BasicUserRoleFactory__uget_MAXSESSIONTIME(this), BasicUserRoleFactory__uget_INACTIVITYTIMEOUT(this)))
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_REVIEWER(this, BasicUserRole__new_4(jr_literal(&jls_46ca27b65e0e, "Reviewer"), 10, BasicUserRoleFactory__uget_MAXSESSIONTIME(this), BasicUserRoleFactory__uget_INACTIVITYTIMEOUT(this)))
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_SHIPPING(this, BasicUserRole__new_4(jr_literal(&jls_70ccc4e360ca, "Shipping"), 11, BasicUserRoleFactory__uget_MAXSESSIONTIME(this), BasicUserRoleFactory__uget_INACTIVITYTIMEOUT(this)))
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_ADJUSTER(this, BasicUserRole__new_4(jr_literal(&jls_10809a7bed6e, "Adjuster"), 12, BasicUserRoleFactory__uget_MAXSESSIONTIME(this), BasicUserRoleFactory__uget_INACTIVITYTIMEOUT(this)))
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_WORKFLOWEDITOR(this, BasicUserRole__new_5(jr_literal(&jls_beba25950b0a, "WorkFlowEditor"), jr_literal(&jls_733dfc73fa83, "WorkFlow Editor"), 13, BasicUserRoleFactory__uget_MAXSESSIONTIME(this), BasicUserRoleFactory__uget_INACTIVITYTIMEOUT(this)))
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_WIZARD(this, BasicUserRole__new_5(jr_literal(&jls_2028d3755e70, "WizardUser"), jr_literal(&jls_3cd498d236a7, "Wizard User"), 14, BasicUserRoleFactory__uget_MAXSESSIONTIME(this), BasicUserRoleFactory__uget_INACTIVITYTIMEOUT(this)))
    if (jexc != 0) {
        return 0
    }
    BasicUserRoleFactory__uset_VIEWEDITOR(this, BasicUserRole__new_5(jr_literal(&jls_3efd83392fec, "ViewEditor"), jr_literal(&jls_438ef692b5e0, "View Editor"), 15, BasicUserRoleFactory__uget_MAXSESSIONTIME(this), BasicUserRoleFactory__uget_INACTIVITYTIMEOUT(this)))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicUserRoleFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BasicUserRoleFactory__initFields(this)
    return 0
}
func BasicUserRoleFactory__new_0() int64 {
    BasicUserRoleFactory__clinit()
    var this int64 = jnew(jcid_BasicUserRoleFactory, jsize_BasicUserRoleFactory)
    _ = this
    BasicUserRoleFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicUserRoleFactory__s_getInstance_0() int64 {
    BasicUserRoleFactory__clinit()
        return BasicUserRoleFactory__sget_instance()
    return 0
    return 0
}
var jls_24e8961debfd int64 = 0
var jls_1a77dfdd4b82 int64 = 0
var jls_c46c27f80ec3 int64 = 0
var jls_771524e35180 int64 = 0
var jls_2d75ead2c87f int64 = 0
var jls_a49968c2982b int64 = 0
var jls_0eeb819bc721 int64 = 0
var jls_6d3a9360fc8c int64 = 0
var jls_ebc1e1416085 int64 = 0
var jls_88e44cde2954 int64 = 0
var jls_01b461a856ff int64 = 0
var jls_1e4d5131bd7d int64 = 0
var jls_13742f6baeca int64 = 0
var jls_60629daa3e89 int64 = 0
var jls_f485e5b6666b int64 = 0
var jls_6c90068d9806 int64 = 0
var jls_75e285ca146b int64 = 0
var jls_013e42f9c945 int64 = 0
var jls_321574b45e99 int64 = 0
var jls_e204842523c5 int64 = 0
var jls_46ca27b65e0e int64 = 0
var jls_70ccc4e360ca int64 = 0
var jls_10809a7bed6e int64 = 0
var jls_beba25950b0a int64 = 0
var jls_733dfc73fa83 int64 = 0
var jls_2028d3755e70 int64 = 0
var jls_3cd498d236a7 int64 = 0
var jls_3efd83392fec int64 = 0
var jls_438ef692b5e0 int64 = 0

