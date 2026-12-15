[**VkDeviceAddressBindingFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressBindingFlagBitsEXT.html) — Bitmask specifying the additional information about a binding event

Bits which **can** be set in [VkDeviceAddressBindingCallbackDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressBindingCallbackDataEXT.html)::`flags` specifying additional information about a binding event are:

```c
// Provided by VK_EXT_device_address_binding_report
typedef enum VkDeviceAddressBindingFlagBitsEXT {
    VK_DEVICE_ADDRESS_BINDING_INTERNAL_OBJECT_BIT_EXT = 0x00000001,
} VkDeviceAddressBindingFlagBitsEXT;
```

## Description

- [VK\_DEVICE\_ADDRESS\_BINDING\_INTERNAL\_OBJECT\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressBindingFlagBitsEXT.html) specifies that [VkDeviceAddressBindingCallbackDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressBindingCallbackDataEXT.html) describes a Vulkan object that has not been made visible to the application via a Vulkan command.

## See Also

[VK\_EXT\_device\_address\_binding\_report](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_address_binding_report.html), [VkDeviceAddressBindingFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressBindingFlagsEXT.html)
