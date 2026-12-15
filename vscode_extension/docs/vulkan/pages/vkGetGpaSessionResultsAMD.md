[**vkGetGpaSessionResultsAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetGpaSessionResultsAMD.html) — Getting the status of a GPA session

Once a GPA session’s results are available, they can be obtained by:

```c
// Provided by VK_AMD_gpa_interface
VkResult vkGetGpaSessionResultsAMD(
    VkDevice device,
    VkGpaSessionAMD gpaSession,
    uint32_t sampleID,
    size_t* pSizeInBytes,
    void* pData);
```

## Parameters

- `device` is the logical device used to create the GPA session.
- `gpaSession` is the session whose results are queried.
- `sampleID` is the sample ID, returned by [vkCmdBeginGpaSampleAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginGpaSampleAMD.html), whose results are to be queried.
- `pSizeInBytes` is a pointer to a `size_t` value related to the size of the results data, as described below.
- `pData` is either `NULL` or a pointer to an array of `pSizeInBytes` bytes where the results will be written.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSessionAMD.html)
