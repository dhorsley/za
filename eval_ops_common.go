
package main

import (
    "reflect"
)

func struct_match(obj any) (name string, count int) {
    val := reflect.ValueOf(obj)
    if !val.IsValid() || val.Kind() != reflect.Struct {
        return "", 0
    }
    if typ := val.Type(); typ.Name() != "" {
        if nativeName, ok := stdNativeStructNameForType(typ); ok {
            return nativeName, 1
        }
    }
    obj_struct_fields := make(map[string]string, 4)
    for i := 0; i < val.NumField(); i++ {
        n := renameSF(val.Type().Field(i).Name)
        t := val.Type().Field(i).Type
        obj_struct_fields[n] = t.String()
    }

    for n, structvalues := range structmaps {
        if len(n) >= 5 && n[0] == 's' && n[1] == 't' && n[2] == 'd' && n[3] == ':' && n[4] == ':' {
            continue
        }
        if val.NumField() != len(structvalues)/4 {
            continue
        }

        sm_struct_fields := make(map[string]string, 4)
        for svpos := 0; svpos < len(structvalues); svpos += 4 {
            pfieldtype := structvalues[svpos+1].(string)
            if pfieldtype == "float" {
                pfieldtype = "float64"
            }
            sm_struct_fields[structvalues[svpos].(string)] = pfieldtype
        }

        structs_equal := true
        for k, v := range sm_struct_fields {
            if obj_v, exists := obj_struct_fields[k]; exists {
                if v != obj_v {
                    structs_equal = false
                    break
                }
            } else {
                structs_equal = false
                break
            }
        }

        if structs_equal {
            count += 1
            name = n
        }
    }
    return
}

