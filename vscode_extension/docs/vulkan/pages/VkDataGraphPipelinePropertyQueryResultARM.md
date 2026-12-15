[**VkDataGraphPipelinePropertyQueryResultARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyQueryResultARM.html) — Structure describing a data graph pipeline property query or result

The `VkDataGraphPipelinePropertyQueryResultARM` structure is defined as:

```c
// Provided by VK_ARM_data_graph
typedef struct VkDataGraphPipelinePropertyQueryResultARM {
    VkStructureType sType;
    void* pNext;
    VkDataGraphPipelinePropertyARM property;
    VkBool32 isText;
    size_t dataSize;
    void* pData;
} VkDataGraphPipelinePropertyQueryResultARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `property` is a [VkDataGraphPipelinePropertyARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyARM.html) specifying the property of the data graph pipeline being queried.
- `isText` specifies whether the returned data is text or opaque data. If `isText` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) then the data returned in `pData` is text and guaranteed to be a null-terminated UTF-8 string.
- `dataSize` is an integer related to the size, in bytes, of the data, as described below.
- `pData` is either `NULL` or a pointer to a block of memory into which the implementation will return the property data.

## Description

If `pData` is `NULL`, then the size, in bytes, of the property data is returned in `dataSize`. Otherwise, `dataSize` **must** be the size of the buffer, in bytes, pointed to by `pData` and on return `dataSize` is overwritten with the number of bytes of data actually written to `pData` including any trailing NUL character. If `dataSize` is less than the size, in bytes, of the property data, at most `dataSize` bytes of data will be written to `pData`, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned by [vkGetDataGraphPipelinePropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDataGraphPipelinePropertiesARM.html) instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), to indicate that not all the available property data was returned. If `isText` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) and `pData` is not `NULL` and `dataSize` is not zero, the last byte written to `pData` will be a NUL character.

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkDataGraphPipelinePropertyARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyARM.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetDataGraphPipelinePropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDataGraphPipelinePropertiesARM.html)
