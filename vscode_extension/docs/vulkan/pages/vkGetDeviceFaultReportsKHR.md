[**vkGetDeviceFaultReportsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultReportsKHR.html) — Reports fault information for the specified device

To retrieve diagnostic information about faults call:

```c
// Provided by VK_KHR_device_fault
VkResult vkGetDeviceFaultReportsKHR(
    VkDevice device,
    uint64_t timeout,
    uint32_t* pFaultCounts,
    VkDeviceFaultInfoKHR* pFaultInfo);
```

## Parameters

- `device` is the logical device from which to query the diagnostic fault information.
- `timeout` is the timeout period in units of nanoseconds. `timeout` is adjusted to the closest value allowed by the implementation-dependent timeout accuracy, which **may** be substantially longer than one nanosecond, and **may** be longer than the requested period.
- `pFaultCounts` is a pointer to an integer related to the number of fault reports available or queried, as described below.
- `pFaultInfo` is `NULL` or a pointer to an array of [VkDeviceFaultInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultInfoKHR.html) structures in which fault information is returned.

## Description

If at least one fault report is available when `vkGetDeviceFaultReportsKHR` is called, then `vkGetDeviceFaultReportsKHR` returns immediately. If no faults have occurred at the time `vkGetDeviceFaultReportsKHR` is called, then `vkGetDeviceFaultReportsKHR` will block and wait until a fault occurs and a report becomes available or until the `timeout` has expired, whichever is sooner.

If `timeout` is zero, then `vkGetDeviceFaultReportsKHR` does not wait, but simply returns the current fault count and reports. [VK\_TIMEOUT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned in this case if no faults have occurred, even though no actual wait was performed.

If a fault has occurred before the `timeout` has expired, `vkGetDeviceFaultReportsKHR` returns [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html). Otherwise, `vkGetDeviceFaultReportsKHR` returns [VK\_TIMEOUT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) after the `timeout` has expired.

If `pFaultInfo` is `NULL`, then the number of fault reports available is returned in `pFaultCounts`. Otherwise, `pFaultCounts` **must** point to a variable set by the application to the number of elements in the `pFaultInfo` array, and on return the variable is overwritten with the number of handles actually written to `pFaultInfo`. If `pFaultCounts` is less than the number of fault reports available, at most `pFaultCounts` structures will be written, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), to indicate that not all the available fault reports were returned.

If more than one fault report is available, they will be returned in order of occurrence via `pFaultInfo`.

Each individual fault report is returned exactly once.

`vkGetDeviceFaultReportsKHR`() **may** be invoked in parallel on different threads, in which case each invocation for a given `device` will return a unique set of reports. No fault report is returned to more than one invocation.

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`, `VK_TIMEOUT`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_device\_fault](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_fault.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkDeviceFaultInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultInfoKHR.html)
