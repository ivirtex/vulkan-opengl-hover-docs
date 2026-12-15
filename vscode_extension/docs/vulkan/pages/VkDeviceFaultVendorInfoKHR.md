[**VkDeviceFaultVendorInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultVendorInfoKHR.html) — Structure specifying vendor-specific fault information

The `VkDeviceFaultVendorInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_device_fault
typedef struct VkDeviceFaultVendorInfoKHR {
    char description[VK_MAX_DESCRIPTION_SIZE];
    uint64_t vendorFaultCode;
    uint64_t vendorFaultData;
} VkDeviceFaultVendorInfoKHR;
```

```c
// Provided by VK_EXT_device_fault
// Equivalent to VkDeviceFaultVendorInfoKHR
typedef VkDeviceFaultVendorInfoKHR VkDeviceFaultVendorInfoEXT;
```

## Members

- `description` is an array of [VK\_MAX\_DESCRIPTION\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_DESCRIPTION_SIZE.html) `char` containing a null-terminated UTF-8 string which is a human readable description of the fault.
- `vendorFaultCode` is the vendor-specific fault code for this fault.
- `vendorFaultData` is the vendor-specific fault data associated with this fault.

## See Also

[VK\_EXT\_device\_fault](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_fault.html), [VK\_KHR\_device\_fault](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_fault.html), [VkDeviceFaultInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultInfoEXT.html), [VkDeviceFaultInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultInfoKHR.html)
