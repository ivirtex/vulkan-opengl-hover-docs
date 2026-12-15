[**VkBufferCollectionImageCreateInfoFUCHSIA**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCollectionImageCreateInfoFUCHSIA.html) — Create a VkBufferCollectionFUCHSIA-compatible VkImage

The `VkBufferCollectionImageCreateInfoFUCHSIA` structure is defined as:

```c
// Provided by VK_FUCHSIA_buffer_collection
typedef struct VkBufferCollectionImageCreateInfoFUCHSIA {
    VkStructureType sType;
    const void* pNext;
    VkBufferCollectionFUCHSIA collection;
    uint32_t index;
} VkBufferCollectionImageCreateInfoFUCHSIA;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `collection` is the [VkBufferCollectionFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCollectionFUCHSIA.html) handle.
- `index` is the index of the buffer in the buffer collection from which the memory will be imported.

### Valid Usage

- `index` **must** be less than [VkBufferCollectionPropertiesFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCollectionPropertiesFUCHSIA.html)::`bufferCount`

## See Also

[VK\_FUCHSIA\_buffer\_collection](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FUCHSIA_buffer_collection.html), [VkBufferCollectionFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCollectionFUCHSIA.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
