[**vkGetDeviceFaultDebugInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultDebugInfoKHR.html) — Retrieve vendor-specific crash dump data for the specified logical device

To retrieve a vendor-specific binary crash dump call:

```c
// Provided by VK_KHR_device_fault
VkResult vkGetDeviceFaultDebugInfoKHR(
    VkDevice device,
    VkDeviceFaultDebugInfoKHR* pDebugInfo);
```

## Parameters

- `device` is the logical device from which to query the crash dump.
- `pDebugInfo` is a pointer to a `VkDeviceFaultDebugInfoKHR` structure which will be populated with the vendor binary data crash dump binary, as described below.

## Description

If `pDebugInfo->pVendorBinaryData` is `NULL`, then the size of any vendor-specific binary crash dump is returned in `pDebugInfo->vendorBinarySize`.

If the `pDebugInfo->pVendorBinaryData` is not `NULL` then it **must** point to a buffer of size `pDebugInfo->vendorBinarySize` bytes.

On return, `pDebugInfo->vendorBinarySize` will be overwritten with the number of bytes actually written to the `pDebugInfo->pVendorBinaryData`.

If `pDebugInfo->pVendorBinaryData` is not `NULL`, then subsequent calls to [vkGetDeviceFaultDebugInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultDebugInfoKHR.html) for the same `device` **must** return identical binary values in the `pDebugInfo->pVendorBinaryData` buffer up to the limit defined by `pDebugInfo->vendorBinarySize`.

If the [vendor-specific crash dumps](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-deviceFaultVendorBinary) feature is not enabled, then implementations **must** set `pDebugInfo`-&gt;vendorBinarySize to zero and **must** not modify `pDebugInfo`-&gt;pVendorBinaryData.

### Valid Usage

- `device` **must** be [lost](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-lost-device)

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_NOT_ENOUGH_SPACE_KHR`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_device\_fault](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_fault.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkDeviceFaultDebugInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultDebugInfoKHR.html)
