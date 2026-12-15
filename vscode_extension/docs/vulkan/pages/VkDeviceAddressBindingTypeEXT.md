[**VkDeviceAddressBindingTypeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressBindingTypeEXT.html) — Enum describing a change in device address bindings

The [VkDeviceAddressBindingTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressBindingTypeEXT.html) enum is defined as:

```c
// Provided by VK_EXT_device_address_binding_report
typedef enum VkDeviceAddressBindingTypeEXT {
    VK_DEVICE_ADDRESS_BINDING_TYPE_BIND_EXT = 0,
    VK_DEVICE_ADDRESS_BINDING_TYPE_UNBIND_EXT = 1,
} VkDeviceAddressBindingTypeEXT;
```

## Description

- [VK\_DEVICE\_ADDRESS\_BINDING\_TYPE\_BIND\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressBindingTypeEXT.html) specifies that a new GPU-accessible virtual address range has been bound.
- [VK\_DEVICE\_ADDRESS\_BINDING\_TYPE\_UNBIND\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressBindingTypeEXT.html) specifies that a GPU-accessible virtual address range has been unbound.

## See Also

[VK\_EXT\_device\_address\_binding\_report](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_address_binding_report.html), [VkDeviceAddressBindingCallbackDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressBindingCallbackDataEXT.html)
