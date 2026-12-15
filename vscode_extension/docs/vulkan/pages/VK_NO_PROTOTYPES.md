[**VK_NO_PROTOTYPES**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NO_PROTOTYPES.html) — Vulkan header file prototype inclusion control

## Description

If the `VK_NO_PROTOTYPES` macro is defined by an application at compile time, prototypes for Vulkan APIs will not be included. Only typedefs for API function pointers will be defined.

This is intended for applications using their own function loader and dispatch mechanism.

If the macro is not defined by the application, prototypes for Vulkan APIs will be included.

## See Also

[VK\_ONLY\_EXPORTED\_PROTOTYPES](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ONLY_EXPORTED_PROTOTYPES.html)
