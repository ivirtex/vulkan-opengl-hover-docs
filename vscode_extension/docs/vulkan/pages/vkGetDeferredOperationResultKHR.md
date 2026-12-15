[**vkGetDeferredOperationResultKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeferredOperationResultKHR.html) — Query the result of a deferred operation

The `vkGetDeferredOperationResultKHR` function is defined as:

```c
// Provided by VK_KHR_deferred_host_operations
VkResult vkGetDeferredOperationResultKHR(
    VkDevice device,
    VkDeferredOperationKHR operation);
```

## Parameters

- `device` is the device which owns `operation`.
- `operation` is the operation whose deferred result is being queried.

## Description

If no command has been deferred on `operation`, `vkGetDeferredOperationResultKHR` returns [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

If the deferred operation is pending, `vkGetDeferredOperationResultKHR` returns [VK\_NOT\_READY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

If the deferred operation is complete, it returns the appropriate return value from the original command. This value **must** be one of the [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) values which could have been returned by the original command if the operation had not been deferred.

### Return Codes

On success, this command returns

`VK_NOT_READY`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_deferred\_host\_operations](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_deferred_host_operations.html), [VkDeferredOperationKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeferredOperationKHR.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
