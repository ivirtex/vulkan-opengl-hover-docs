[**VkDeviceFaultInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultInfoEXT.html) — Structure specifying device fault information

The `VkDeviceFaultInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_device_fault
typedef struct VkDeviceFaultInfoEXT {
    VkStructureType sType;
    void* pNext;
    char description[VK_MAX_DESCRIPTION_SIZE];
    VkDeviceFaultAddressInfoKHR* pAddressInfos;
    VkDeviceFaultVendorInfoKHR* pVendorInfos;
    void* pVendorBinaryData;
} VkDeviceFaultInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `description` is an array of [VK\_MAX\_DESCRIPTION\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_DESCRIPTION_SIZE.html) `char` containing a null-terminated UTF-8 string which is a human readable description of the fault.
- `pAddressInfos` is `NULL` or a pointer to an array of [VkDeviceFaultAddressInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressInfoEXT.html) structures describing either memory accesses which **may** have caused a page fault, or describing active instruction pointers at the time of the fault. The length of `pAddressInfos` is specified by the [VkDeviceFaultCountsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultCountsEXT.html)::`addressInfoCount` value passed to [vkGetDeviceFaultInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultInfoEXT.html). If not `NULL`, each element of `pAddressInfos` describes a bounded region of GPU virtual address space containing either the GPU virtual address accessed, or the value of an active instruction pointer.
- `pVendorInfos` is `NULL` or a pointer to an array of [VkDeviceFaultVendorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultVendorInfoEXT.html) structures describing vendor-specific fault information. The length of `pVendorInfos` is specified by the [VkDeviceFaultCountsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultCountsEXT.html)::`vendorInfoCount` value passed to [vkGetDeviceFaultInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultInfoEXT.html).
- `pVendorBinaryData` is `NULL` or a pointer to memory which will be populated with a vendor-specific binary crash dump, as described in [Vendor Binary Crash Dumps](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vendor-binary-crash-dumps). The size of `pVendorBinaryData` is specified by the [VkDeviceFaultCountsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultCountsEXT.html)::`vendorBinarySize` value passed to [vkGetDeviceFaultInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultInfoEXT.html).

## Description

An implementation **should** populate as many members of [VkDeviceFaultInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultInfoEXT.html) as possible, given the information available at the time of the fault and the constraints of the implementation itself.

Due to hardware limitations, `pAddressInfos` describes ranges of GPU virtual address space, rather than precise addresses. The precise memory address accessed or the precise value of the instruction pointer **must** lie within the region described.

> Each element of `pAddressInfos` describes either:
>
> - A memory access which may have triggered a page fault and may have contributed to device loss
> - The value of an active instruction pointer at the time a fault occurred. This value may be indicative of the active pipeline or shader at the time of device loss
>
> Comparison of the GPU virtual addresses described by `pAddressInfos` to GPU virtual address ranges reported by the `VK_EXT_device_address_binding_report` extension may allow applications to correlate between these addresses and Vulkan objects. Applications should be aware that these addresses may also correspond to resources internal to an implementation, which will not be reported via the `VK_EXT_device_address_binding_report` extension.

## See Also

[VK\_EXT\_device\_fault](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_fault.html), [VkDeviceFaultAddressInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressInfoKHR.html), [VkDeviceFaultVendorInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultVendorInfoKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetDeviceFaultInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultInfoEXT.html)
