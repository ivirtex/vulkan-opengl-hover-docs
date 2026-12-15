[**VkDeviceFaultInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultInfoKHR.html) — Structure specifying device fault information

The `VkDeviceFaultInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_device_fault
typedef struct VkDeviceFaultInfoKHR {
    VkStructureType sType;
    void* pNext;
    VkDeviceFaultFlagsKHR flags;
    uint64_t groupId;
    char description[VK_MAX_DESCRIPTION_SIZE];
    VkDeviceFaultAddressInfoKHR faultAddressInfo;
    VkDeviceFaultAddressInfoKHR instructionAddressInfo;
    VkDeviceFaultVendorInfoKHR vendorInfo;
} VkDeviceFaultInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkDeviceFaultFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultFlagBitsKHR.html) values giving information as to the type of fault and which additional fields have been populated by the driver provide further information.
- `groupId` is a monotonically increasing value for associating multiple entries with a single fault.
- `description` is an array of [VK\_MAX\_DESCRIPTION\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_DESCRIPTION_SIZE.html) `char` containing a null-terminated UTF-8 string which is a human readable description of the fault.
- `faultAddressInfo` is a [VkDeviceFaultAddressInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressInfoKHR.html) structure providing details of the memory access which caused a fault.
- `instructionAddressInfo` is a [VkDeviceFaultAddressInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressInfoKHR.html) structure providing details of the GPU instruction which caused a fault.
- `vendorInfo` is a [VkDeviceFaultVendorInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultVendorInfoKHR.html) structure providing vendor specific fault information.

## Description

An implementation **should** populate as many members of [VkDeviceFaultInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultInfoKHR.html) as possible, given the information available at the time of the fault and the constraints of the implementation itself.

A single error **may** generate multiple instances of `VkDeviceFaultInfoKHR`. For example, multiple page faults **may** be generated, with the `faultAddressInfo` member of each instance identifying a different memory address. In this case, all instances of `VkDeviceFaultInfoKHR` **should** share the same `groupId` where the implementation can reasonably ascertain this association.

Due to hardware limitations, `faultAddressInfo` and `instructionAddressInfo` describe ranges of GPU virtual address space, rather than precise addresses. The precise memory address accessed or the precise value of the instruction pointer **must** lie within the region described.

> Each `VkDeviceFaultInfoKHR` reported may (depending on the `flags` set) provide:
>
> - A memory access which may have triggered a page fault and may have contributed to device loss
> - The value of an active instruction pointer at the time a fault occurred. This value may be indicative of the active pipeline or shader at the time of device loss
>
> Comparison of the GPU virtual addresses described by `faultAddressInfo` or `instructionAddressInfo` to GPU virtual address ranges reported by the `VK_EXT_device_address_binding_report` extension may allow applications to correlate between these addresses and Vulkan objects. Applications should be aware that these addresses may also correspond to resources internal to an implementation, which will not be reported via the `VK_EXT_device_address_binding_report` extension.

## See Also

[VK\_KHR\_device\_fault](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_fault.html), [VkDeviceFaultAddressInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressInfoKHR.html), [VkDeviceFaultFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultFlagsKHR.html), [VkDeviceFaultVendorInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultVendorInfoKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetDeviceFaultReportsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultReportsKHR.html)
