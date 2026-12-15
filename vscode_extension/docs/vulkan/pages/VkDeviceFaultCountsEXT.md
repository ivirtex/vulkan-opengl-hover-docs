[**VkDeviceFaultCountsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultCountsEXT.html) — Structure specifying device fault information

The `VkDeviceFaultCountsEXT` structure is defined as:

```c
// Provided by VK_EXT_device_fault
typedef struct VkDeviceFaultCountsEXT {
    VkStructureType sType;
    void* pNext;
    uint32_t addressInfoCount;
    uint32_t vendorInfoCount;
    VkDeviceSize vendorBinarySize;
} VkDeviceFaultCountsEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `addressInfoCount` is the number of [VkDeviceFaultAddressInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressInfoEXT.html) structures describing either memory accesses which **may** have caused a page fault, or the addresses of active instructions at the time of the fault.
- `vendorInfoCount` is the number of [VkDeviceFaultVendorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultVendorInfoEXT.html) structures describing vendor-specific fault information.
- `vendorBinarySize` is the size in bytes of a vendor-specific binary crash dump, which may provide additional information when imported into external tools.

## See Also

[VK\_EXT\_device\_fault](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_fault.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetDeviceFaultInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultInfoEXT.html)
