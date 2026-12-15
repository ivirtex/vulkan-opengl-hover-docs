[**VKAPI_NODISCARD**](https://docs.vulkan.org/refpages/latest/refpages/source/VKAPI_NODISCARD.html) — Vulkan result type attribute macro

`VKAPI_NODISCARD` is a macro placed in the declaration of the [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) type, between `enum` and the type name.

```c
// Provided by VK_VERSION_1_0
#ifndef VKAPI_NODISCARD
    #define VKAPI_NODISCARD
#endif
```

## Description

If the macro is not defined by the application, it is defined as empty, and the header behaves as if it were not present.

An application **can** define `VKAPI_NODISCARD` at compile time to request that the compiler diagnose calls whose [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) return value is ignored. For example, when compiling as C++17 or C23:

```
cc "-DVKAPI_NODISCARD=[[nodiscard]]" ...    (GCC, Clang)
cl "/DVKAPI_NODISCARD=[[nodiscard]]" ...    (MSVC)
```

Because the attribute is on the type rather than on individual command prototypes, it also applies to calls through `PFN_vk*` function pointers. A result can be discarded deliberately by casting it to `void`.

> `VKAPI_NODISCARD` only affects translation units in which it is defined. Defining it as a compiler option for an application’s or library’s own source files enables the diagnostic for that code alone. A library that defines `VKAPI_NODISCARD` in a header it provides to other code also enables the diagnostic in that code, so defining it only as a compiler option is recommended.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
