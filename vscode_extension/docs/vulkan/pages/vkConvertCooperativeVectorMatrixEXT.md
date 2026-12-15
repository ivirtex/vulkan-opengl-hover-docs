[**vkConvertCooperativeVectorMatrixEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkConvertCooperativeVectorMatrixEXT.html) — Convert a cooperative vector matrix from one layout and type to another

To query the size of a cooperative vector matrix, or to convert a matrix to another layout and type, call:

```c
// Provided by VK_EXT_cooperative_vector
VkResult vkConvertCooperativeVectorMatrixEXT(
    VkDevice device,
    const VkConvertCooperativeVectorMatrixInfoEXT* pInfo);
```

```c
// Provided by VK_NV_cooperative_vector
// Equivalent to vkConvertCooperativeVectorMatrixEXT
VkResult vkConvertCooperativeVectorMatrixNV(
    VkDevice device,
    const VkConvertCooperativeVectorMatrixInfoEXT* pInfo);
```

## Parameters

- `device` is the device.
- `pInfo` is a pointer to a [VkConvertCooperativeVectorMatrixInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkConvertCooperativeVectorMatrixInfoEXT.html) structure containing information about the layout conversion.

## Description

If `pInfo->dstData` is `NULL`, then the number of bytes required to store the converted matrix is returned in `pDstSize`. Otherwise, `pInfo->pDstSize` **must** point to a variable set by the user to the number of bytes in `pInfo->dstData`, and on return the variable is overwritten with the number of bytes actually written to `pInfo->dstData`. `pInfo->srcData` **can** be `NULL` when `pInfo->dstData` is `NULL`.

### Valid Usage

- If `pInfo->srcData.hostAddress` is `NULL`, then `pInfo->dstData.hostAddress` **must** be `NULL`
- If `pInfo->srcData.hostAddress` is not `NULL`, then `pInfo->srcSize` **must** be large enough to contain the source matrix, based either on the standard matrix layout or based on the size filled out by this command
- If `pInfo->dstData.hostAddress` is not `NULL`, then the value pointed to by `pInfo->pDstSize` **must** be large enough to contain the destination matrix, based either on the standard matrix layout or based on the size filled out by this command
- If `pInfo->dstData.hostAddress` is not `NULL`, the source and destination memory ranges **must** not overlap

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_cooperative\_vector](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_cooperative_vector.html), [VK\_NV\_cooperative\_vector](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cooperative_vector.html), [VkConvertCooperativeVectorMatrixInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkConvertCooperativeVectorMatrixInfoEXT.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
