[**VK_NO_STDDEF_H**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NO_STDDEF_H.html) — Control definition of types

## Description

If the `VK_NO_STDDEF_H` macro is defined by the application at compile time, `size_t`, **must** also be defined by the application. Otherwise, the Vulkan headers will not compile. If `VK_NO_STDDEF_H` is not defined, the system `<stddef.h>` is used to define this type.
