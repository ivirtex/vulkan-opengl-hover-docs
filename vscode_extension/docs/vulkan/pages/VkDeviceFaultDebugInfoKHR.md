[**VkDeviceFaultDebugInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultDebugInfoKHR.html) — Structure allowing retrieval of the vendor binary crash dump

The `VkDeviceFaultDebugInfoKHR` structure is defined as:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `vendorBinarySize` is the size in bytes of a vendor-specific binary crash dump, which **may** provide additional information when imported into external tools.
- `pVendorBinaryData` is `NULL` or a pointer to `vendorBinarySize` number of bytes of data, which will be populated with a vendor-specific binary crash dump, as described in [Vendor Binary Crash Dumps](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vendor-binary-crash-dumps).

```c
// Provided by VK_KHR_device_fault
typedef struct VkDeviceFaultDebugInfoKHR {
    VkStructureType sType;
    void* pNext;
    uint32_t vendorBinarySize;
    void* pVendorBinaryData;
} VkDeviceFaultDebugInfoKHR;
```

## See Also

[VK\_KHR\_device\_fault](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_fault.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetDeviceFaultDebugInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultDebugInfoKHR.html)
