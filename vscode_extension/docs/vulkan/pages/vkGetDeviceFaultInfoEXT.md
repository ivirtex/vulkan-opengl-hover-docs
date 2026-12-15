[**vkGetDeviceFaultInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultInfoEXT.html) — Reports fault information for the specified device

To retrieve diagnostic information about faults that **may** have caused device loss, call:

```c
// Provided by VK_EXT_device_fault
VkResult vkGetDeviceFaultInfoEXT(
    VkDevice device,
    VkDeviceFaultCountsEXT* pFaultCounts,
    VkDeviceFaultInfoEXT* pFaultInfo);
```

## Parameters

- `device` is the logical device from which to query the diagnostic fault information.
- `pFaultCounts` is a pointer to a [VkDeviceFaultCountsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultCountsEXT.html) structure in which counts for structures describing additional fault information are returned.
- `pFaultInfo` is `NULL` or a pointer to a [VkDeviceFaultInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultInfoEXT.html) structure in which fault information is returned.

## Description

If `pFaultInfo` is `NULL`, then the counts of corresponding additional fault information structures available are returned in the `addressInfoCount` and `vendorInfoCount` members of `pFaultCounts`. Additionally, the size of any vendor-specific binary crash dump is returned in the `vendorBinarySize` member of `pFaultCounts`.

If `pFaultInfo` is not `NULL`, `pFaultCounts` **must** point to a [VkDeviceFaultCountsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultCountsEXT.html) structure with each structure count or size member (`addressInfoCount`, `vendorInfoCount`, `vendorBinarySize`) set by the application to the number of elements in the corresponding output array member of `pFaultInfo` (`pAddressInfos` and `pVendorInfos`), or to the size of the output buffer in bytes (`pVendorBinaryData`). On return, each structure count member is overwritten with the number of structures actually written to the corresponding output array member of `pFaultInfo`. Similarly, `vendorBinarySize` is overwritten with the number of bytes actually written to the `pVendorBinaryData` member of `pFaultInfo`.

If the [vendor-specific crash dumps](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-deviceFaultVendorBinaryEXT) feature is not enabled, then implementations **must** set `pFaultCounts`-&gt;vendorBinarySize to zero and **must** not modify `pFaultInfo`-&gt;pVendorBinaryData.

If any `pFaultCounts` structure count member is less than the number of corresponding fault properties available, at most structure count (`addressInfoCount`, `vendorInfoCount`) elements will be written to the associated `pFaultInfo` output array. Similarly, if `vendorBinarySize` is less than the size in bytes of the available crash dump data, at most `vendorBinarySize` elements will be written to `pVendorBinaryData`.

If `pFaultInfo` is `NULL`, then subsequent calls to [vkGetDeviceFaultInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultInfoEXT.html) for the same `device` **must** return identical values in the `addressInfoCount`, `vendorInfoCount` and `vendorBinarySize` members of `pFaultCounts`.

If `pFaultInfo` is not `NULL`, then subsequent calls to [vkGetDeviceFaultInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultInfoEXT.html) for the same `device` **must** return identical values in the output members of `pFaultInfo` (`pAddressInfos`, `pVendorInfos`, `pVendorBinaryData`), up to the limits described by the structure count and buffer size members of `pFaultCounts` (`addressInfoCount`, `vendorInfoCount`, `vendorBinarySize`).

If the sizes of the output members of `pFaultInfo` increase for a subsequent call to [vkGetDeviceFaultInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultInfoEXT.html), then supplementary information **may** be returned in the additional available space.

If [vkGetDeviceFaultReportsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultReportsKHR.html) has been called for `device`, then the values returned by subsequent calls to [vkGetDeviceFaultInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultInfoEXT.html) for the same `device` are implementation-dependent.

If any `pFaultCounts` structure count member is smaller than the number of corresponding fault properties available, or if `pFaultCounts`-&gt;vendorBinarySize is smaller than the size in bytes of the generated binary crash dump data, [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), to indicate that not all the available properties were returned.

If `pFaultCounts`-&gt;vendorBinarySize is less than what is necessary to store the [binary crash dump header](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vendor-binary-crash-dumps), nothing will be written to `pFaultInfo`-&gt;pVendorBinaryData and zero will be written to `pFaultCounts`-&gt;vendorBinarySize.

### Valid Usage

- `device` **must** be in the *lost* state
- If the value referenced by `pFaultCounts->addressInfoCount` is not `0`, and `pFaultInfo->pAddressInfos` is not `NULL`, `pFaultInfo->pAddressInfos` **must** be a valid pointer to an array of `pFaultCounts->addressInfoCount` [VkDeviceFaultAddressInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressInfoEXT.html) structures
- If the value referenced by `pFaultCounts->vendorInfoCount` is not `0`, and `pFaultInfo->pVendorInfos` is not `NULL`, `pFaultInfo->pVendorInfos` **must** be a valid pointer to an array of `pFaultCounts->vendorInfoCount` [VkDeviceFaultVendorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultVendorInfoEXT.html) structures
- If the value referenced by `pFaultCounts->vendorBinarySize` is not `0`, and `pFaultInfo->pVendorBinaryData` is not `NULL`, `pFaultInfo->pVendorBinaryData` **must** be a valid pointer to an array of `pFaultCounts->vendorBinarySize` bytes

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_device\_fault](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_fault.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkDeviceFaultCountsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultCountsEXT.html), [VkDeviceFaultInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultInfoEXT.html)
