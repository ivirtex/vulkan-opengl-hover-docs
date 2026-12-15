[**VK_NO_STDINT_H**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NO_STDINT_H.html) — Control definition of types

## Description

If the `VK_NO_STDINT_H` macro is defined by the application at compile time, extended integer types used by the Vulkan API, such as `uint8_t`, **must** also be defined by the application. Otherwise, the Vulkan headers will not compile. If `VK_NO_STDINT_H` is not defined, the system `<stdint.h>` is used to define these types. There is a fallback path when Microsoft Visual Studio version 2008 and earlier versions are detected at compile time.
