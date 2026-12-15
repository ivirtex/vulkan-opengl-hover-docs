[**VkDeviceFaultVendorBinaryHeaderVersionKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultVendorBinaryHeaderVersionKHR.html) — Encode vendor binary crash dump version

Possible values of the `headerVersion` value of the crash dump header are:

```c
// Provided by VK_KHR_device_fault
typedef enum VkDeviceFaultVendorBinaryHeaderVersionKHR {
    VK_DEVICE_FAULT_VENDOR_BINARY_HEADER_VERSION_ONE_KHR = 1,
    VK_DEVICE_FAULT_VENDOR_BINARY_HEADER_VERSION_ONE_EXT = VK_DEVICE_FAULT_VENDOR_BINARY_HEADER_VERSION_ONE_KHR,
} VkDeviceFaultVendorBinaryHeaderVersionKHR;
```

```c
// Provided by VK_EXT_device_fault
// Equivalent to VkDeviceFaultVendorBinaryHeaderVersionKHR
typedef VkDeviceFaultVendorBinaryHeaderVersionKHR VkDeviceFaultVendorBinaryHeaderVersionEXT;
```

## Description

- [VK\_DEVICE\_FAULT\_VENDOR\_BINARY\_HEADER\_VERSION\_ONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultVendorBinaryHeaderVersionEXT.html) specifies version one of the binary crash dump header.

## See Also

[VK\_EXT\_device\_fault](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_fault.html), [VK\_KHR\_device\_fault](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_fault.html), [VkDeviceFaultVendorBinaryHeaderVersionOneKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultVendorBinaryHeaderVersionOneKHR.html), [vkGetDeviceFaultInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultInfoEXT.html)
